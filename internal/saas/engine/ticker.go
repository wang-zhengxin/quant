package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"quantsaas/internal/protocol/agentws"
	"quantsaas/internal/quant/market"
	"quantsaas/internal/quant/strategy"
	"quantsaas/internal/saas/store"
)

type Dispatcher interface {
	IsOnline(userID string) bool
	SendToAgent(userID string, cmd agentws.TradeCommand) error
}

type Ticker struct {
	db         *gorm.DB
	cfg        Config
	logger     *zap.Logger
	dispatcher Dispatcher
}

type pendingDispatch struct {
	UserID      string
	ExecutionID string
	Command     agentws.TradeCommand
}

func NewTicker(db *gorm.DB, cfg Config, logger *zap.Logger, dispatchers ...Dispatcher) *Ticker {
	var dispatcher Dispatcher
	if len(dispatchers) > 0 {
		dispatcher = dispatchers[0]
	}
	return &Ticker{db: db, cfg: cfg.normalized(), logger: logger, dispatcher: dispatcher}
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
	pending, err := store.ListPendingExecutionsForInstance(t.db.WithContext(ctx), instance.ID)
	if err != nil {
		return err
	}
	if len(pending) > 0 {
		return t.writeAudit(ctx, instance.UserID, "spot_execution_pending_block", map[string]any{"instanceId": instance.ID, "pendingCount": len(pending)})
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
	if len(output.Intents) > 0 && (t.dispatcher == nil || !t.dispatcher.IsOnline(instance.UserID)) {
		return t.writeAudit(ctx, instance.UserID, "agent_offline_skip_execution", map[string]any{"instanceId": instance.ID, "barTime": latest.OpenTime})
	}
	dispatches, advanced, err := t.persistOutput(ctx, instance, portfolio, latest, output)
	if err != nil {
		return err
	}
	if err := t.dispatchCommands(ctx, dispatches); err != nil {
		return err
	}
	if !advanced {
		return t.persistTickState(ctx, instance, portfolio, latest, output)
	}
	return nil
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

func (t *Ticker) persistOutput(ctx context.Context, instance store.StrategyInstance, portfolio store.PortfolioState, latest store.KLine, output strategy.StrategyOutput) ([]pendingDispatch, bool, error) {
	if len(output.Intents) == 0 {
		return nil, true, t.persistTickState(ctx, instance, portfolio, latest, output)
	}
	now := t.cfg.Now()
	dispatches := make([]pendingDispatch, 0, len(output.Intents))
	err := t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, intent := range output.Intents {
			attempt, err := nextDispatchAttempt(tx, instance.ID, latest.OpenTime, i)
			if err != nil {
				return err
			}
			cmd, err := tradeCommandFromIntent(instance.ID, latest.OpenTime, i, attempt, intent)
			if err != nil {
				return err
			}
			execution := store.SpotExecution{
				ID:            fmt.Sprintf("exec-%s", cmd.ClientOrderID),
				InstanceID:    instance.ID,
				ClientOrderID: cmd.ClientOrderID,
				Status:        store.ExecutionStatusPending,
				Side:          cmd.Action,
				Engine:        cmd.Engine,
				LotType:       cmd.LotType,
				Symbol:        cmd.Symbol,
				Quantity:      intent.Quantity,
				AmountUSDT:    cmd.AmountUSDT,
				Price:         intent.Price,
				Reason:        intent.Reason,
				BarTime:       latest.OpenTime,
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
			dispatches = append(dispatches, pendingDispatch{UserID: instance.UserID, ExecutionID: execution.ID, Command: cmd})
		}
		return nil
	})
	return dispatches, false, err
}

func (t *Ticker) persistTickState(ctx context.Context, instance store.StrategyInstance, portfolio store.PortfolioState, latest store.KLine, output strategy.StrategyOutput) error {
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
		return tx.Create(&store.EquitySnapshot{ID: fmt.Sprintf("snap-%s-%d", instance.ID, latest.OpenTime.Unix()), InstanceID: instance.ID, Time: latest.OpenTime, TotalAssets: output.Equity, PassiveBenchmark: latest.Close}).Error
	})
}

func tradeCommandFromIntent(instanceID string, barTime time.Time, index int, attempt int64, intent strategy.Intent) (agentws.TradeCommand, error) {
	cmd := agentws.TradeCommand{
		ClientOrderID: fmt.Sprintf("%s-%s-%d-%d-%d", instanceID, agentws.EngineMicro, barTime.Unix(), index, attempt),
		Engine:        agentws.EngineMicro,
		Symbol:        intent.Symbol,
		LotType:       agentws.LotTypeFloating,
	}
	switch strings.ToLower(intent.Side) {
	case "buy":
		cmd.Action = agentws.ActionBuy
		cmd.AmountUSDT = intent.Quantity * intent.Price
	case "sell":
		cmd.Action = agentws.ActionSell
		cmd.QtyAsset = intent.Quantity
	default:
		return agentws.TradeCommand{}, fmt.Errorf("unsupported intent side %q", intent.Side)
	}
	if err := agentws.ValidateTradeCommand(cmd); err != nil {
		return agentws.TradeCommand{}, err
	}
	return cmd, nil
}

func nextDispatchAttempt(db *gorm.DB, instanceID string, barTime time.Time, index int) (int64, error) {
	var count int64
	prefix := fmt.Sprintf("%s-%s-%d-%d-", instanceID, agentws.EngineMicro, barTime.Unix(), index)
	err := db.Model(&store.SpotExecution{}).
		Where("instance_id = ? AND bar_time = ? AND client_order_id LIKE ?", instanceID, barTime, prefix+"%").
		Count(&count).Error
	return count + 1, err
}

func (t *Ticker) dispatchCommands(ctx context.Context, dispatches []pendingDispatch) error {
	for _, dispatch := range dispatches {
		if err := t.dispatcher.SendToAgent(dispatch.UserID, dispatch.Command); err != nil {
			now := t.cfg.Now()
			_ = t.db.WithContext(ctx).Model(&store.SpotExecution{}).Where("id = ? AND status = ?", dispatch.ExecutionID, store.ExecutionStatusPending).Updates(map[string]any{"status": store.ExecutionStatusFailed, "failure_reason": err.Error(), "filled_at": now}).Error
			return err
		}
		sentAt := t.cfg.Now()
		if err := t.db.WithContext(ctx).Model(&store.SpotExecution{}).Where("id = ?", dispatch.ExecutionID).Update("sent_at", sentAt).Error; err != nil {
			return err
		}
		if err := t.writeAudit(ctx, dispatch.UserID, "spot_execution_sent", map[string]any{"clientOrderId": dispatch.Command.ClientOrderID}); err != nil {
			return err
		}
	}
	return nil
}

func (t *Ticker) writeAudit(ctx context.Context, userID, action string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return t.db.WithContext(ctx).Create(&store.AuditLog{ID: fmt.Sprintf("audit-%s-%d", action, now.UnixNano()), UserID: userID, Action: action, Payload: datatypes.JSON(raw), CreatedAt: now}).Error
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
