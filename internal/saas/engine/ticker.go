package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"quantsaas/internal/quant/market"
	"quantsaas/internal/quant/strategy"
	"quantsaas/internal/saas/store"
)

type Ticker struct {
	db     *gorm.DB
	cfg    Config
	logger *zap.Logger
}

func NewTicker(db *gorm.DB, cfg Config, logger *zap.Logger) *Ticker {
	return &Ticker{db: db, cfg: cfg.normalized(), logger: logger}
}

func (t *Ticker) TickAll(ctx context.Context) error {
	var instances []store.StrategyInstance
	if err := t.db.WithContext(ctx).Where("status = ?", "running").Order("created_at asc").Find(&instances).Error; err != nil {
		return err
	}
	for _, instance := range instances {
		if err := t.TickInstance(ctx, instance.ID); err != nil {
			t.logger.Warn("instance tick failed", zap.String("instance_id", instance.ID), zap.Error(err))
		}
	}
	return t.updateSystemRuntime(ctx, "running")
}

func (t *Ticker) TickInstance(ctx context.Context, instanceID string) error {
	var instance store.StrategyInstance
	if err := t.db.WithContext(ctx).First(&instance, "id = ?", instanceID).Error; err != nil {
		return err
	}
	if instance.Status != "running" {
		return nil
	}
	if t.cfg.SeedBars {
		if err := store.SeedKLines(t.db.WithContext(ctx), instance.Symbol, store.IntervalOneMinute, t.cfg.SeedBarCount); err != nil {
			return err
		}
	}
	latest, err := t.latestCompletedKLine(ctx, instance.Symbol)
	if err != nil {
		return err
	}
	if latest.ID == "" {
		return nil
	}
	if err := store.EnsurePortfolioState(t.db.WithContext(ctx), instance); err != nil {
		return err
	}
	if err := store.EnsureRuntimeState(t.db.WithContext(ctx), instance.ID); err != nil {
		return err
	}

	var portfolio store.PortfolioState
	if err := t.db.WithContext(ctx).First(&portfolio, "instance_id = ?", instance.ID).Error; err != nil {
		return err
	}
	if !portfolio.LastProcessedBarTime.IsZero() && !latest.OpenTime.After(portfolio.LastProcessedBarTime) {
		return nil
	}

	var runtimeState store.StrategyRuntimeState
	if err := t.db.WithContext(ctx).First(&runtimeState, "instance_id = ?", instance.ID).Error; err != nil {
		return err
	}
	klines, err := t.recentKLines(ctx, instance.Symbol)
	if err != nil {
		return err
	}
	output, err := t.runStep(instance, portfolio, runtimeState, klines)
	if err != nil {
		return err
	}
	return t.persistOutput(ctx, instance, portfolio, latest, output)
}

func (t *Ticker) latestCompletedKLine(ctx context.Context, symbol string) (store.KLine, error) {
	var kline store.KLine
	cutoff := t.cfg.Now().Add(-time.Duration(t.cfg.BarIntervalSeconds) * time.Second)
	err := t.db.WithContext(ctx).Where("symbol = ? AND interval = ? AND close_time <= ?", symbol, store.IntervalOneMinute, cutoff).Order("open_time desc").First(&kline).Error
	if err == nil {
		return kline, nil
	}
	if err == gorm.ErrRecordNotFound {
		return store.KLine{}, nil
	}
	return store.KLine{}, err
}

func (t *Ticker) recentKLines(ctx context.Context, symbol string) ([]store.KLine, error) {
	var rows []store.KLine
	if err := t.db.WithContext(ctx).Where("symbol = ? AND interval = ?", symbol, store.IntervalOneMinute).Order("open_time desc").Limit(60).Find(&rows).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows, nil
}

func (t *Ticker) runStep(instance store.StrategyInstance, portfolio store.PortfolioState, runtimeState store.StrategyRuntimeState, klines []store.KLine) (strategy.StrategyOutput, error) {
	converted := make([]market.KLine, 0, len(klines))
	for _, row := range klines {
		converted = append(converted, market.KLine{OpenTime: row.OpenTime, CloseTime: row.CloseTime, Open: row.Open, High: row.High, Low: row.Low, Close: row.Close, Volume: row.Volume})
	}
	closes, timestamps := market.ToClosesAndTimestamps(converted)
	runtime, err := decodeRuntimeState(runtimeState.State)
	if err != nil {
		return strategy.StrategyOutput{}, err
	}
	input := strategy.StrategyInput{
		Closes:     closes,
		Timestamps: timestamps,
		Portfolio: strategy.PortfolioSnapshot{
			Cash:           portfolio.USDTBalance,
			ActivePosition: portfolio.FloatBTC,
			SealedPosition: portfolio.ColdSealedBTC,
		},
		Runtime: runtime,
		Params:  strategy.DefaultParams(),
	}
	output := strategy.Step(input)
	for i := range output.Intents {
		output.Intents[i].Symbol = instance.Symbol
	}
	return output, nil
}

func (t *Ticker) persistOutput(ctx context.Context, instance store.StrategyInstance, portfolio store.PortfolioState, latest store.KLine, output strategy.StrategyOutput) error {
	runtimeJSON, err := json.Marshal(output.Runtime)
	if err != nil {
		return err
	}
	now := t.cfg.Now()
	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		portfolio.TotalEquity = output.Equity
		portfolio.LastProcessedBarTime = latest.OpenTime
		if err := tx.Save(&portfolio).Error; err != nil {
			return err
		}
		if err := tx.Model(&store.StrategyRuntimeState{}).Where("instance_id = ?", instance.ID).Updates(map[string]any{"state": datatypes.JSON(runtimeJSON)}).Error; err != nil {
			return err
		}
		updates := map[string]any{
			"total_assets":       output.Equity,
			"active_position":    portfolio.FloatBTC,
			"available_funds":    portfolio.USDTBalance,
			"last_decision_at":   now,
			"decision_count":     gorm.Expr("decision_count + ?", 1),
			"long_term_position": output.TargetActivePosition,
		}
		if len(output.Intents) > 0 {
			updates["monthly_trades"] = gorm.Expr("monthly_trades + ?", len(output.Intents))
		}
		if err := tx.Model(&store.StrategyInstance{}).Where("id = ?", instance.ID).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.Create(&store.EquitySnapshot{ID: fmt.Sprintf("snap-%s-%d", instance.ID, latest.OpenTime.Unix()), InstanceID: instance.ID, Time: latest.OpenTime, TotalAssets: output.Equity, PassiveBenchmark: latest.Close}).Error; err != nil {
			return err
		}
		for i, intent := range output.Intents {
			execution := store.SpotExecution{
				ID:         fmt.Sprintf("exec-%s-%d-%d", instance.ID, latest.OpenTime.Unix(), i),
				InstanceID: instance.ID,
				Status:     store.ExecutionStatusPending,
				Side:       intent.Side,
				Symbol:     intent.Symbol,
				Quantity:   intent.Quantity,
				Price:      intent.Price,
				Reason:     intent.Reason,
				BarTime:    latest.OpenTime,
			}
			if err := tx.Create(&execution).Error; err != nil {
				return err
			}
			payload, err := json.Marshal(execution)
			if err != nil {
				return err
			}
			if err := tx.Create(&store.AuditLog{ID: fmt.Sprintf("audit-%s", execution.ID), UserID: instance.UserID, Action: "spot_execution_pending", Payload: datatypes.JSON(payload), CreatedAt: now}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (t *Ticker) updateSystemRuntime(ctx context.Context, status string) error {
	return t.db.WithContext(ctx).Model(&store.SystemRuntime{}).Where("id = ?", "default").Updates(map[string]any{
		"engine_status":     status,
		"last_heartbeat_at": t.cfg.Now(),
	}).Error
}

func decodeRuntimeState(raw datatypes.JSON) (strategy.RuntimeState, error) {
	if len(raw) == 0 {
		return strategy.RuntimeState{}, nil
	}
	var runtime strategy.RuntimeState
	if err := json.Unmarshal(raw, &runtime); err != nil {
		return strategy.RuntimeState{}, err
	}
	return runtime, nil
}
