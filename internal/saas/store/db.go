package store

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := AutoMigrate(db); err != nil {
		return nil, err
	}
	if err := Seed(db); err != nil {
		return nil, err
	}
	return db, nil
}

func Seed(db *gorm.DB) error {
	if err := seedTemplates(db); err != nil {
		return err
	}
	return seedSystemRuntime(db)
}

func seedTemplates(db *gorm.DB) error {
	templates := []StrategyTemplate{
		{ID: "dynamic-balance-btc", Name: "动态均衡策略", Description: "在长期配置与短期调仓之间自动保持平衡，适合希望持续参与 BTC 市场的用户。", Symbol: "BTC/USDT", Exchange: "Bitget Spot", Color: "#2dd4bf", SupportsOptimization: true},
		{ID: "dynamic-balance-eth", Name: "以太增长策略", Description: "面向 ETH 的稳健配置模板，强调资产留存与市场波动中的再平衡。", Symbol: "ETH/USDT", Exchange: "Bitget Spot", Color: "#0ea5e9", SupportsOptimization: true},
		{ID: "dynamic-balance-sol", Name: "高波动观察策略", Description: "适合小资金观察高波动资产表现，默认采用更保守的资金使用节奏。", Symbol: "SOL/USDT", Exchange: "Bitget Spot", Color: "#ff8c6b", SupportsOptimization: true},
	}
	for _, template := range templates {
		if err := db.FirstOrCreate(&template, StrategyTemplate{ID: template.ID}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedSystemRuntime(db *gorm.DB) error {
	runtime := SystemRuntime{
		ID:              "default",
		EngineStatus:    "paused",
		LastHeartbeatAt: time.Now().UTC(),
		AgentVersion:    "unavailable",
		AgentOnline:     false,
		APIConfigured:   false,
	}
	return db.FirstOrCreate(&runtime, SystemRuntime{ID: runtime.ID}).Error
}

func SeedEquitySnapshots(db *gorm.DB, instance StrategyInstance) error {
	var count int64
	if err := db.Model(&EquitySnapshot{}).Where("instance_id = ?", instance.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC()
	snapshots := make([]EquitySnapshot, 0, 90)
	startAssets := instance.TotalAssets * 0.94
	startBenchmark := instance.TotalAssets * 0.92
	for i := 89; i >= 0; i-- {
		index := 89 - i
		growth := 1 + float64(index)*0.0009
		benchmarkGrowth := 1 + float64(index)*0.00065
		snapshots = append(snapshots, EquitySnapshot{
			ID:               fmt.Sprintf("snap-%s-%03d", instance.ID, index),
			InstanceID:       instance.ID,
			Time:             now.AddDate(0, 0, -i),
			TotalAssets:      startAssets * growth,
			PassiveBenchmark: startBenchmark * benchmarkGrowth,
		})
	}
	return db.Create(&snapshots).Error
}

func EnsurePortfolioState(db *gorm.DB, instance StrategyInstance) error {
	portfolio := PortfolioState{
		ID:            fmt.Sprintf("portfolio-%s", instance.ID),
		InstanceID:    instance.ID,
		USDTBalance:   instance.AvailableFunds,
		FloatBTC:      instance.ActivePosition,
		ColdSealedBTC: instance.SealedAssets,
		TotalEquity:   instance.TotalAssets,
	}
	return db.FirstOrCreate(&portfolio, PortfolioState{InstanceID: instance.ID}).Error
}

func EnsureRuntimeState(db *gorm.DB, instanceID string) error {
	runtime := StrategyRuntimeState{
		ID:         fmt.Sprintf("runtime-%s", instanceID),
		InstanceID: instanceID,
		State:      datatypes.JSON([]byte(`{}`)),
	}
	return db.FirstOrCreate(&runtime, StrategyRuntimeState{InstanceID: instanceID}).Error
}

func SeedKLines(db *gorm.DB, symbol, interval string, count int) error {
	if count <= 0 {
		return nil
	}
	var existing int64
	if err := db.Model(&KLine{}).Where("symbol = ? AND interval = ?", symbol, interval).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}

	basePrice := seedBasePrice(symbol)
	baseTime := time.Now().UTC().Truncate(time.Minute).Add(-time.Duration(count+1) * time.Minute)
	klines := make([]KLine, 0, count)
	for i := 0; i < count; i++ {
		openTime := baseTime.Add(time.Duration(i) * time.Minute)
		trend := 1 + float64(i)*0.001
		wave := float64((i%7)-3) * 0.0007
		closePrice := basePrice * (trend + wave)
		openPrice := closePrice * (1 - 0.0008)
		high := closePrice * 1.0015
		low := openPrice * 0.9985
		klines = append(klines, KLine{
			ID:        fmt.Sprintf("kline-%s-%s-%03d", normalizeSymbolID(symbol), interval, i),
			Symbol:    symbol,
			Interval:  interval,
			OpenTime:  openTime,
			CloseTime: openTime.Add(time.Minute),
			Open:      openPrice,
			High:      high,
			Low:       low,
			Close:     closePrice,
			Volume:    100 + float64(i),
		})
	}
	return db.Create(&klines).Error
}

func seedBasePrice(symbol string) float64 {
	switch strings.ToUpper(symbol) {
	case "BTC/USDT", "BTCUSDT":
		return 65000
	case "ETH/USDT", "ETHUSDT":
		return 3200
	case "SOL/USDT", "SOLUSDT":
		return 150
	default:
		return 100
	}
}

func normalizeSymbolID(symbol string) string {
	replacer := strings.NewReplacer("/", "-", "_", "-", " ", "-")
	return strings.ToLower(replacer.Replace(symbol))
}
