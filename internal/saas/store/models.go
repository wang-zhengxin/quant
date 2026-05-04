package store

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	IntervalOneMinute = "1m"

	LotTypeDeadStack  = "dead_stack"
	LotTypeFloating   = "floating"
	LotTypeColdSealed = "cold_sealed"

	ExecutionStatusPending = "pending"
	ExecutionStatusFilled  = "filled"
	ExecutionStatusFailed  = "failed"

	ExecutionEngineMacro = "MACRO"
	ExecutionEngineMicro = "MICRO"
)

type User struct {
	ID           string `gorm:"primaryKey;size:64"`
	Email        string `gorm:"uniqueIndex;not null;size:255"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"not null;size:32;default:lab"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type StrategyTemplate struct {
	ID                   string `gorm:"primaryKey;size:64"`
	Name                 string `gorm:"not null;size:120"`
	Description          string `gorm:"not null"`
	Symbol               string `gorm:"not null;size:32"`
	Exchange             string `gorm:"not null;size:64"`
	Color                string `gorm:"not null;size:32"`
	SupportsOptimization bool   `gorm:"not null"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type StrategyInstance struct {
	ID               string `gorm:"primaryKey;size:64"`
	UserID           string `gorm:"index;not null;size:64"`
	TemplateID       string `gorm:"index;not null;size:64"`
	Name             string `gorm:"not null;size:160"`
	Symbol           string `gorm:"not null;size:32"`
	Status           string `gorm:"not null;size:32;default:stopped"`
	TotalAssets      float64
	LongTermPosition float64
	ActivePosition   float64
	AvailableFunds   float64
	SealedAssets     float64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	LastDecisionAt   time.Time
	DecisionCount    int
	MonthlyTrades    int

	User     User             `gorm:"foreignKey:UserID"`
	Template StrategyTemplate `gorm:"foreignKey:TemplateID"`
}

type EquitySnapshot struct {
	ID               string `gorm:"primaryKey;size:64"`
	InstanceID       string `gorm:"index;not null;size:64"`
	Time             time.Time
	TotalAssets      float64
	PassiveBenchmark float64
	CreatedAt        time.Time
}

type KLine struct {
	ID        string    `gorm:"primaryKey;size:64"`
	Symbol    string    `gorm:"uniqueIndex:idx_kline_symbol_interval_open;not null;size:32"`
	Interval  string    `gorm:"uniqueIndex:idx_kline_symbol_interval_open;not null;size:16"`
	OpenTime  time.Time `gorm:"uniqueIndex:idx_kline_symbol_interval_open;not null"`
	CloseTime time.Time `gorm:"not null"`
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
	CreatedAt time.Time
}

type PortfolioState struct {
	ID                   string `gorm:"primaryKey;size:64"`
	InstanceID           string `gorm:"uniqueIndex;not null;size:64"`
	USDTBalance          float64
	DeadBTC              float64
	FloatBTC             float64
	ColdSealedBTC        float64
	TotalEquity          float64
	LastProcessedBarTime time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type StrategyRuntimeState struct {
	ID         string         `gorm:"primaryKey;size:64"`
	InstanceID string         `gorm:"uniqueIndex;not null;size:64"`
	State      datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type SpotLot struct {
	ID         string `gorm:"primaryKey;size:64"`
	InstanceID string `gorm:"index;not null;size:64"`
	LotType    string `gorm:"index;not null;size:32"`
	Quantity   float64
	CostBasis  float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type SpotExecution struct {
	ID            string `gorm:"primaryKey;size:64"`
	InstanceID    string `gorm:"index;not null;size:64"`
	ClientOrderID string `gorm:"uniqueIndex;not null;size:96"`
	Status        string `gorm:"index;not null;size:32"`
	Side          string `gorm:"not null;size:16"`
	Engine        string `gorm:"not null;size:16"`
	LotType       string `gorm:"not null;size:32"`
	Symbol        string `gorm:"not null;size:32"`
	Quantity      float64
	AmountUSDT    float64
	Price         float64
	Reason        string `gorm:"not null;size:160"`
	FailureReason string `gorm:"size:255"`
	BarTime       time.Time
	AckedAt       *time.Time
	SentAt        *time.Time
	FilledAt      *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type TradeRecord struct {
	ID            string `gorm:"primaryKey;size:64"`
	InstanceID    string `gorm:"index;not null;size:64"`
	ClientOrderID string `gorm:"index;not null;size:96"`
	Side          string `gorm:"not null;size:16"`
	Engine        string `gorm:"not null;size:16"`
	LotType       string `gorm:"not null;size:32"`
	Symbol        string `gorm:"not null;size:32"`
	Quantity      float64
	Price         float64
	Fee           float64
	ExecutedAt    time.Time
	CreatedAt     time.Time
}

type AgentRuntime struct {
	ID              string `gorm:"primaryKey;size:64"`
	UserID          string `gorm:"uniqueIndex;not null;size:64"`
	AgentOnline     bool
	APIConfigured   bool
	AgentVersion    string `gorm:"not null;size:64"`
	LastHeartbeatAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type SystemRuntime struct {
	ID              string `gorm:"primaryKey;size:64"`
	EngineStatus    string `gorm:"not null;size:32"`
	LastHeartbeatAt time.Time
	AgentVersion    string `gorm:"not null;size:64"`
	AgentOnline     bool
	APIConfigured   bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type EvolutionTask struct {
	ID                string `gorm:"primaryKey;size:64"`
	InstanceID        string `gorm:"index;not null;size:64"`
	Status            string `gorm:"not null;size:32"`
	CurrentGeneration int
	MaxGenerations    int
	BestScore         float64
	MaxDrawdown       float64
	StartedAt         time.Time
	FinishedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type GeneRecord struct {
	ID          string `gorm:"primaryKey;size:64"`
	Role        string `gorm:"index;not null;size:32"`
	ScoreTotal  float64
	MaxDrawdown float64
	Scores      datatypes.JSON `gorm:"type:jsonb"`
	ParamPack   datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BacktestResult struct {
	ID             string `gorm:"primaryKey;size:64"`
	InstanceID     string `gorm:"index;not null;size:64"`
	Status         string `gorm:"not null;size:32"`
	TotalReturn    float64
	AlphaToPassive float64
	MaxDrawdown    float64
	Sharpe         float64
	Snapshots      datatypes.JSON `gorm:"type:jsonb"`
	WindowScores   datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type AuditLog struct {
	ID        string         `gorm:"primaryKey;size:64"`
	UserID    string         `gorm:"index;size:64"`
	Action    string         `gorm:"index;not null;size:120"`
	Payload   datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt time.Time
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&StrategyTemplate{},
		&StrategyInstance{},
		&EquitySnapshot{},
		&KLine{},
		&PortfolioState{},
		&StrategyRuntimeState{},
		&SpotLot{},
		&SpotExecution{},
		&TradeRecord{},
		&AgentRuntime{},
		&SystemRuntime{},
		&EvolutionTask{},
		&GeneRecord{},
		&BacktestResult{},
		&AuditLog{},
	)
}
