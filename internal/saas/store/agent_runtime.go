package store

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

func UpsertAgentRuntime(db *gorm.DB, userID, version string, apiConfigured bool, heartbeat time.Time) error {
	runtime := AgentRuntime{
		ID:              fmt.Sprintf("agent-runtime-%s", userID),
		UserID:          userID,
		AgentOnline:     true,
		APIConfigured:   apiConfigured,
		AgentVersion:    version,
		LastHeartbeatAt: heartbeat,
	}
	return db.Where(AgentRuntime{UserID: userID}).Assign(runtime).FirstOrCreate(&runtime).Error
}

func MarkAgentOffline(db *gorm.DB, userID string) error {
	return db.Model(&AgentRuntime{}).Where("user_id = ?", userID).Update("agent_online", false).Error
}

func GetAgentRuntime(db *gorm.DB, userID string) (AgentRuntime, error) {
	var runtime AgentRuntime
	err := db.First(&runtime, "user_id = ?", userID).Error
	if err == gorm.ErrRecordNotFound {
		return AgentRuntime{}, nil
	}
	return runtime, err
}
