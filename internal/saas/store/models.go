package store

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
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
		&SystemRuntime{},
		&EvolutionTask{},
		&GeneRecord{},
		&BacktestResult{},
		&AuditLog{},
	)
}
