package api

import (
	"encoding/json"
	"time"

	"quantsaas/internal/saas/store"
)

type UserDTO struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type AuthResponse struct {
	Token string  `json:"token"`
	User  UserDTO `json:"user"`
}

type SystemStatusDTO struct {
	APIConfigured bool   `json:"apiConfigured"`
	AgentOnline   bool   `json:"agentOnline"`
	EngineStatus  string `json:"engineStatus"`
	LastHeartbeat string `json:"lastHeartbeatAt"`
	AgentVersion  string `json:"agentVersion"`
}

type StrategyInstanceDTO struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	TemplateID       string  `json:"templateId"`
	TemplateName     string  `json:"templateName"`
	Symbol           string  `json:"symbol"`
	Status           string  `json:"status"`
	TotalAssets      float64 `json:"totalAssets"`
	LongTermPosition float64 `json:"longTermPosition"`
	ActivePosition   float64 `json:"activePosition"`
	AvailableFunds   float64 `json:"availableFunds"`
	SealedAssets     float64 `json:"sealedAssets"`
	CreatedAt        string  `json:"createdAt"`
	LastDecisionAt   string  `json:"lastDecisionAt"`
	DecisionCount    int     `json:"decisionCount"`
	MonthlyTrades    int     `json:"monthlyTrades"`
}

type EquitySnapshotDTO struct {
	Time             string  `json:"time"`
	TotalAssets      float64 `json:"totalAssets"`
	PassiveBenchmark float64 `json:"passiveBenchmark"`
}

type OptimizationTaskDTO struct {
	ID                string  `json:"id"`
	InstanceID        string  `json:"instanceId"`
	Status            string  `json:"status"`
	CurrentGeneration int     `json:"currentGeneration"`
	MaxGenerations    int     `json:"maxGenerations"`
	BestScore         float64 `json:"bestScore"`
	MaxDrawdown       float64 `json:"maxDrawdown"`
	StartedAt         string  `json:"startedAt"`
	FinishedAt        *string `json:"finishedAt,omitempty"`
}

type ParameterScoresDTO struct {
	SixMonths   float64 `json:"sixMonths"`
	TwoYears    float64 `json:"twoYears"`
	FiveYears   float64 `json:"fiveYears"`
	FullHistory float64 `json:"fullHistory"`
}

type ParameterRecordDTO struct {
	ID          string             `json:"id"`
	Role        string             `json:"role"`
	CreatedAt   string             `json:"createdAt"`
	ScoreTotal  float64            `json:"scoreTotal"`
	MaxDrawdown float64            `json:"maxDrawdown"`
	Scores      ParameterScoresDTO `json:"scores"`
}

type BacktestResultDTO struct {
	ID             string              `json:"id"`
	Status         string              `json:"status"`
	TotalReturn    float64             `json:"totalReturn"`
	AlphaToPassive float64             `json:"alphaToPassive"`
	MaxDrawdown    float64             `json:"maxDrawdown"`
	Sharpe         float64             `json:"sharpe"`
	Snapshots      []EquitySnapshotDTO `json:"snapshots"`
	WindowScores   ParameterScoresDTO  `json:"windowScores"`
}

func toUserDTO(user store.User) UserDTO {
	return UserDTO{ID: user.ID, Email: user.Email, Role: user.Role}
}

func toSystemStatusDTO(runtime store.SystemRuntime) SystemStatusDTO {
	return SystemStatusDTO{
		APIConfigured: runtime.APIConfigured,
		AgentOnline:   runtime.AgentOnline,
		EngineStatus:  runtime.EngineStatus,
		LastHeartbeat: runtime.LastHeartbeatAt.Format(time.RFC3339),
		AgentVersion:  runtime.AgentVersion,
	}
}

func toInstanceDTO(instance store.StrategyInstance) StrategyInstanceDTO {
	return StrategyInstanceDTO{
		ID:               instance.ID,
		Name:             instance.Name,
		TemplateID:       instance.TemplateID,
		TemplateName:     instance.Template.Name,
		Symbol:           instance.Symbol,
		Status:           instance.Status,
		TotalAssets:      instance.TotalAssets,
		LongTermPosition: instance.LongTermPosition,
		ActivePosition:   instance.ActivePosition,
		AvailableFunds:   instance.AvailableFunds,
		SealedAssets:     instance.SealedAssets,
		CreatedAt:        instance.CreatedAt.Format(time.RFC3339),
		LastDecisionAt:   instance.LastDecisionAt.Format(time.RFC3339),
		DecisionCount:    instance.DecisionCount,
		MonthlyTrades:    instance.MonthlyTrades,
	}
}

func toEquitySnapshotDTO(snapshot store.EquitySnapshot) EquitySnapshotDTO {
	return EquitySnapshotDTO{Time: snapshot.Time.Format(time.RFC3339), TotalAssets: snapshot.TotalAssets, PassiveBenchmark: snapshot.PassiveBenchmark}
}

func toTaskDTO(task store.EvolutionTask) OptimizationTaskDTO {
	var finishedAt *string
	if task.FinishedAt != nil {
		value := task.FinishedAt.Format(time.RFC3339)
		finishedAt = &value
	}
	return OptimizationTaskDTO{
		ID:                task.ID,
		InstanceID:        task.InstanceID,
		Status:            task.Status,
		CurrentGeneration: task.CurrentGeneration,
		MaxGenerations:    task.MaxGenerations,
		BestScore:         task.BestScore,
		MaxDrawdown:       task.MaxDrawdown,
		StartedAt:         task.StartedAt.Format(time.RFC3339),
		FinishedAt:        finishedAt,
	}
}

func toParameterRecordDTO(record store.GeneRecord) ParameterRecordDTO {
	scores := ParameterScoresDTO{}
	if len(record.Scores) > 0 {
		_ = json.Unmarshal(record.Scores, &scores)
	}
	return ParameterRecordDTO{
		ID:          record.ID,
		Role:        geneRoleToFrontend(record.Role),
		CreatedAt:   record.CreatedAt.Format(time.RFC3339),
		ScoreTotal:  record.ScoreTotal,
		MaxDrawdown: record.MaxDrawdown,
		Scores:      scores,
	}
}

func toBacktestResultDTO(result store.BacktestResult) BacktestResultDTO {
	snapshots := []EquitySnapshotDTO{}
	windowScores := ParameterScoresDTO{}
	if len(result.Snapshots) > 0 {
		_ = json.Unmarshal(result.Snapshots, &snapshots)
	}
	if len(result.WindowScores) > 0 {
		_ = json.Unmarshal(result.WindowScores, &windowScores)
	}
	return BacktestResultDTO{
		ID:             result.ID,
		Status:         result.Status,
		TotalReturn:    result.TotalReturn,
		AlphaToPassive: result.AlphaToPassive,
		MaxDrawdown:    result.MaxDrawdown,
		Sharpe:         result.Sharpe,
		Snapshots:      snapshots,
		WindowScores:   windowScores,
	}
}

func geneRoleToFrontend(role string) string {
	switch role {
	case "champion":
		return "current_best"
	case "challenger":
		return "candidate"
	case "retired":
		return "archived"
	default:
		return role
	}
}

func frontendRoleToGene(role string) string {
	switch role {
	case "current_best":
		return "champion"
	case "candidate":
		return "challenger"
	case "archived":
		return "retired"
	default:
		return role
	}
}
