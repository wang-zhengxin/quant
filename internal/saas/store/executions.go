package store

import "gorm.io/gorm"

func FindPendingExecutionByClientOrderID(db *gorm.DB, clientOrderID string) (SpotExecution, error) {
	var execution SpotExecution
	err := db.First(&execution, "client_order_id = ? AND status = ?", clientOrderID, ExecutionStatusPending).Error
	return execution, err
}

func ListPendingExecutionsForInstance(db *gorm.DB, instanceID string) ([]SpotExecution, error) {
	var executions []SpotExecution
	err := db.Where("instance_id = ? AND status = ?", instanceID, ExecutionStatusPending).Order("created_at asc").Find(&executions).Error
	return executions, err
}

func FindSingleRunningInstanceForUser(db *gorm.DB, userID string) (StrategyInstance, error) {
	var instance StrategyInstance
	err := db.Where("user_id = ? AND status = ?", userID, "running").Order("created_at asc").First(&instance).Error
	return instance, err
}

func HasOtherRunningInstanceForUser(db *gorm.DB, userID, excludeInstanceID string) (bool, error) {
	var count int64
	err := db.Model(&StrategyInstance{}).Where("user_id = ? AND status = ? AND id <> ?", userID, "running", excludeInstanceID).Count(&count).Error
	return count > 0, err
}

func LockUserInstances(db *gorm.DB, userID string) error {
	var instances []StrategyInstance
	return db.Set("gorm:query_option", "FOR UPDATE").Where("user_id = ?", userID).Find(&instances).Error
}
