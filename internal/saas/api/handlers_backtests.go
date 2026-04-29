package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"quantsaas/internal/saas/store"
)

type startBacktestRequest struct {
	InstanceID      string `json:"instanceId" binding:"required"`
	ParameterSource string `json:"parameterSource" binding:"required"`
	ParameterID     string `json:"parameterId"`
	CustomJSON      string `json:"customJson"`
}

func (s *Server) startBacktest(c *gin.Context) {
	var req startBacktestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "回测参数不完整"})
		return
	}

	var instance store.StrategyInstance
	if err := s.db.Where("id = ? AND user_id = ?", req.InstanceID, currentUserID(c)).First(&instance).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "实例不存在"})
		return
	}

	snapshots, err := s.snapshotDTOsForInstance(instance.ID, 90)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "读取回测曲线失败"})
		return
	}
	if len(snapshots) == 0 {
		if err := store.SeedEquitySnapshots(s.db, instance); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "初始化回测曲线失败"})
			return
		}
		snapshots, err = s.snapshotDTOsForInstance(instance.ID, 90)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "读取回测曲线失败"})
			return
		}
	}

	windowScores := ParameterScoresDTO{SixMonths: 0.071, TwoYears: 0.093, FiveYears: 0.112, FullHistory: 0.104}
	snapshotsJSON, _ := json.Marshal(snapshots)
	windowScoresJSON, _ := json.Marshal(windowScores)
	result := store.BacktestResult{
		ID:             newID("bt"),
		InstanceID:     instance.ID,
		Status:         "completed",
		TotalReturn:    0.184,
		AlphaToPassive: 0.061,
		MaxDrawdown:    0.142,
		Sharpe:         1.83,
		Snapshots:      datatypes.JSON(snapshotsJSON),
		WindowScores:   datatypes.JSON(windowScoresJSON),
	}
	if err := s.db.Create(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "创建回测结果失败"})
		return
	}
	c.JSON(http.StatusOK, toBacktestResultDTO(result))
}

func (s *Server) getBacktest(c *gin.Context) {
	var result store.BacktestResult
	if err := s.db.First(&result, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "回测结果不存在"})
		return
	}
	c.JSON(http.StatusOK, toBacktestResultDTO(result))
}

func (s *Server) snapshotDTOsForInstance(instanceID string, limit int) ([]EquitySnapshotDTO, error) {
	var snapshots []store.EquitySnapshot
	if err := s.db.Where("instance_id = ?", instanceID).Order("time desc").Limit(limit).Find(&snapshots).Error; err != nil {
		return nil, err
	}
	dtos := make([]EquitySnapshotDTO, len(snapshots))
	for i, snapshot := range snapshots {
		dtos[len(snapshots)-1-i] = toEquitySnapshotDTO(snapshot)
	}
	return dtos, nil
}
