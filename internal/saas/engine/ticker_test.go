package engine

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"quantsaas/internal/saas/store"
)

func TestTickerProcessesRunningInstanceOncePerBar(t *testing.T) {
	db := newTestDB(t)
	instance := seedTickerInstance(t, db, "running")
	now := time.Date(2026, 4, 29, 12, 0, 0, 0, time.UTC)
	seedTickerKLines(t, db, instance.Symbol, now)
	ticker := NewTicker(db, Config{Enabled: true, BarIntervalSeconds: 60, SeedBars: false, Now: func() time.Time { return now }}, zap.NewNop())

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
