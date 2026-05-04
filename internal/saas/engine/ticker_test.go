package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"quantsaas/internal/protocol/agentws"
	"quantsaas/internal/saas/store"
)

func TestTickerProcessesRunningInstanceOncePerBar(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "running")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop(), &stubDispatcher{online: true})

	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("TickAll returned error: %v", err)
	}
	var afterFirst store.StrategyInstance
	if err := db.First(&afterFirst, "id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read instance: %v", err)
	}
	if afterFirst.DecisionCount != 1 {
		t.Fatalf("decision count after first tick = %d, want 1", afterFirst.DecisionCount)
	}
	var snapshots int64
	if err := db.Model(&store.EquitySnapshot{}).Where("instance_id = ?", instance.ID).Count(&snapshots).Error; err != nil {
		t.Fatalf("count snapshots: %v", err)
	}
	if snapshots != 1 {
		t.Fatalf("snapshots after first tick = %d, want 1", snapshots)
	}

	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("second TickAll returned error: %v", err)
	}
	var afterSecond store.StrategyInstance
	if err := db.First(&afterSecond, "id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read instance: %v", err)
	}
	if afterSecond.DecisionCount != 1 {
		t.Fatalf("decision count after duplicate tick = %d, want 1", afterSecond.DecisionCount)
	}
	if err := db.Model(&store.EquitySnapshot{}).Where("instance_id = ?", instance.ID).Count(&snapshots).Error; err != nil {
		t.Fatalf("count snapshots: %v", err)
	}
	if snapshots != 1 {
		t.Fatalf("snapshots after duplicate tick = %d, want 1", snapshots)
	}
}

func TestTickerSkipsStoppedInstance(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "stopped")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop())

	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("TickAll returned error: %v", err)
	}
	var after store.StrategyInstance
	if err := db.First(&after, "id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read instance: %v", err)
	}
	if after.DecisionCount != 0 {
		t.Fatalf("decision count = %d, want 0", after.DecisionCount)
	}
}

func TestTickerOfflineAgentDoesNotCreateExecutionOrAdvanceWatermark(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "running")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop(), &stubDispatcher{online: false})

	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("TickAll returned error: %v", err)
	}
	var executions int64
	if err := db.Model(&store.SpotExecution{}).Where("instance_id = ?", instance.ID).Count(&executions).Error; err != nil {
		t.Fatalf("count executions: %v", err)
	}
	if executions != 0 {
		t.Fatalf("executions = %d, want 0", executions)
	}
	var portfolio store.PortfolioState
	if err := db.First(&portfolio, "instance_id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read portfolio: %v", err)
	}
	if !portfolio.LastProcessedBarTime.IsZero() {
		t.Fatalf("watermark = %v, want zero", portfolio.LastProcessedBarTime)
	}
}

func TestTickerOnlineAgentCreatesExecutionAndSendsCommand(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "running")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	dispatcher := &stubDispatcher{online: true}
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop(), dispatcher)

	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("TickAll returned error: %v", err)
	}
	if len(dispatcher.commands) != 1 {
		t.Fatalf("commands = %d, want 1", len(dispatcher.commands))
	}
	if dispatcher.commands[0].Action != agentws.ActionBuy || dispatcher.commands[0].AmountUSDT <= 0 {
		t.Fatalf("unexpected command: %+v", dispatcher.commands[0])
	}
	var execution store.SpotExecution
	if err := db.First(&execution, "client_order_id = ?", dispatcher.commands[0].ClientOrderID).Error; err != nil {
		t.Fatalf("read execution: %v", err)
	}
	if execution.Status != store.ExecutionStatusPending || execution.SentAt == nil {
		t.Fatalf("unexpected execution: %+v", execution)
	}
}

func TestTickerPendingExecutionBlocksNextDispatch(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "running")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	pending := store.SpotExecution{ID: "exec-pending", InstanceID: instance.ID, ClientOrderID: "order-pending", Status: store.ExecutionStatusPending, Side: agentws.ActionBuy, Engine: agentws.EngineMicro, LotType: agentws.LotTypeFloating, Symbol: instance.Symbol, AmountUSDT: 100, Price: 100, Reason: "test", BarTime: now}
	if err := db.Create(&pending).Error; err != nil {
		t.Fatalf("seed pending execution: %v", err)
	}
	dispatcher := &stubDispatcher{online: true}
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop(), dispatcher)

	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("TickAll returned error: %v", err)
	}
	if len(dispatcher.commands) != 0 {
		t.Fatalf("commands = %d, want 0", len(dispatcher.commands))
	}
	var portfolio store.PortfolioState
	if err := db.First(&portfolio, "instance_id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read portfolio: %v", err)
	}
	if !portfolio.LastProcessedBarTime.IsZero() {
		t.Fatalf("watermark = %v, want zero", portfolio.LastProcessedBarTime)
	}
}

func TestTickerSendFailureDoesNotAdvanceWatermarkAndAllowsRetry(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "running")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	dispatcher := &stubDispatcher{online: true, sendErr: errDispatchFailed}
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop(), dispatcher)

	if err := ticker.TickInstance(context.Background(), instance.ID); err == nil {
		t.Fatal("expected dispatch failure")
	}
	var portfolio store.PortfolioState
	if err := db.First(&portfolio, "instance_id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read portfolio: %v", err)
	}
	if !portfolio.LastProcessedBarTime.IsZero() {
		t.Fatalf("watermark = %v, want zero", portfolio.LastProcessedBarTime)
	}
	var failed store.SpotExecution
	if err := db.First(&failed, "instance_id = ? AND status = ?", instance.ID, store.ExecutionStatusFailed).Error; err != nil {
		t.Fatalf("read failed execution: %v", err)
	}

	dispatcher.sendErr = nil
	if err := ticker.TickAll(context.Background()); err != nil {
		t.Fatalf("retry TickAll returned error: %v", err)
	}
	if len(dispatcher.commands) != 2 {
		t.Fatalf("commands = %d, want 2", len(dispatcher.commands))
	}
	if dispatcher.commands[0].ClientOrderID == dispatcher.commands[1].ClientOrderID {
		t.Fatalf("retry reused client order id %q", dispatcher.commands[1].ClientOrderID)
	}
	var pending store.SpotExecution
	if err := db.First(&pending, "instance_id = ? AND status = ?", instance.ID, store.ExecutionStatusPending).Error; err != nil {
		t.Fatalf("read pending execution: %v", err)
	}
	if pending.ClientOrderID == failed.ClientOrderID || pending.SentAt == nil {
		t.Fatalf("unexpected retry execution: %+v", pending)
	}
	if err := db.First(&portfolio, "instance_id = ?", instance.ID).Error; err != nil {
		t.Fatalf("read portfolio after retry: %v", err)
	}
	if portfolio.LastProcessedBarTime.IsZero() {
		t.Fatal("expected watermark after successful retry")
	}
}

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := store.AutoMigrate(db); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	if err := db.Create(&store.SystemRuntime{ID: "default", EngineStatus: "paused", AgentVersion: "test"}).Error; err != nil {
		t.Fatalf("seed system runtime: %v", err)
	}
	return db
}

func seedTickerInstance(t *testing.T, db *gorm.DB, status string) store.StrategyInstance {
	t.Helper()
	instance := store.StrategyInstance{ID: "inst-test", UserID: "user-test", TemplateID: "dynamic-balance-btc", Name: "Test", Symbol: "BTC/USDT", Status: status, TotalAssets: 1000, AvailableFunds: 1000}
	if err := db.Create(&instance).Error; err != nil {
		t.Fatalf("seed instance: %v", err)
	}
	if err := store.EnsurePortfolioState(db, instance); err != nil {
		t.Fatalf("ensure portfolio: %v", err)
	}
	if err := store.EnsureRuntimeState(db, instance.ID); err != nil {
		t.Fatalf("ensure runtime: %v", err)
	}
	return instance
}

func seedTickerKLines(t *testing.T, db *gorm.DB, symbol string, now time.Time) {
	t.Helper()
	klines := make([]store.KLine, 0, 20)
	start := now.Add(-25 * time.Minute)
	for i := 0; i < 20; i++ {
		openTime := start.Add(time.Duration(i) * time.Minute)
		klines = append(klines, store.KLine{ID: "kline-test-" + openTime.Format("150405"), Symbol: symbol, Interval: store.IntervalOneMinute, OpenTime: openTime, CloseTime: openTime.Add(time.Minute), Open: 100 + float64(i), High: 101 + float64(i), Low: 99 + float64(i), Close: 100 + float64(i), Volume: 100})
	}
	if err := db.Create(&klines).Error; err != nil {
		t.Fatalf("seed klines: %v", err)
	}
}

var errDispatchFailed = errors.New("dispatch failed")

type stubDispatcher struct {
	online   bool
	sendErr  error
	commands []agentws.TradeCommand
}

func (s *stubDispatcher) IsOnline(userID string) bool {
	return s.online
}

func (s *stubDispatcher) SendToAgent(userID string, cmd agentws.TradeCommand) error {
	s.commands = append(s.commands, cmd)
	return s.sendErr
}
