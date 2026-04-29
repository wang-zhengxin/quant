package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"quantsaas/internal/saas/store"
)

type startEvolutionRequest struct {
	InstanceID     string `json:"instanceId" binding:"required"`
	PopulationSize int    `json:"populationSize"`
	MaxGenerations int    `json:"maxGenerations" binding:"required"`
	SpawnMode      string `json:"spawnMode"`
	ManualJSON     string `json:"manualJson"`
}

func (s *Server) listEvolutionTasks(c *gin.Context) {
	var tasks []store.EvolutionTask
	if err := s.db.Order("started_at desc").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "读取优化任务失败"})
		return
	}
	dtos := make([]OptimizationTaskDTO, 0, len(tasks))
	for _, task := range tasks {
		dtos = append(dtos, toTaskDTO(task))
	}
	c.JSON(http.StatusOK, dtos)
}

func (s *Server) startEvolutionTask(c *gin.Context) {
	var req startEvolutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "优化任务参数不完整"})
		return
	}
	if req.MaxGenerations <= 0 {
		req.MaxGenerations = 25
	}

	var instance store.StrategyInstance
	if err := s.db.Where("id = ? AND user_id = ?", req.InstanceID, currentUserID(c)).First(&instance).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "实例不存在"})
		return
	}

	task := store.EvolutionTask{
		ID:                newID("opt"),
		InstanceID:        instance.ID,
		Status:            "running",
		CurrentGeneration: 1,
		MaxGenerations:    req.MaxGenerations,
		BestScore:         0.081,
		MaxDrawdown:       0.28,
		StartedAt:         time.Now().UTC(),
	}
	if err := s.db.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "创建优化任务失败"})
		return
	}
	c.JSON(http.StatusOK, toTaskDTO(task))
}

func (s *Server) listGenomes(c *gin.Context) {
	if err := s.ensureSeedGenomes(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "初始化参数库失败"})
		return
	}

	var records []store.GeneRecord
	if err := s.db.Order("created_at desc").Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "读取参数库失败"})
		return
	}
	dtos := make([]ParameterRecordDTO, 0, len(records))
	for _, record := range records {
		dtos = append(dtos, toParameterRecordDTO(record))
	}
	c.JSON(http.StatusOK, dtos)
}

func (s *Server) promoteGenome(c *gin.Context) {
	id := c.Param("id")
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&store.GeneRecord{}).Where("role = ?", "champion").Update("role", "retired").Error; err != nil {
			return err
		}
		var record store.GeneRecord
		if err := tx.First(&record, "id = ?", id).Error; err != nil {
			return err
		}
		record.Role = "champion"
		return tx.Save(&record).Error
	}); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "候选参数不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"promotedId": id})
}

func (s *Server) ensureSeedGenomes() error {
	var count int64
	if err := s.db.Model(&store.GeneRecord{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	scores, _ := json.Marshal(ParameterScoresDTO{SixMonths: 0.071, TwoYears: 0.093, FiveYears: 0.112, FullHistory: 0.104})
	candidateScores, _ := json.Marshal(ParameterScoresDTO{SixMonths: 0.083, TwoYears: 0.101, FiveYears: 0.118, FullHistory: 0.109})
	paramPack := datatypes.JSON([]byte(`{"version":"stage1","source":"placeholder"}`))
	records := []store.GeneRecord{
		{ID: newID("gene"), Role: "champion", ScoreTotal: 0.104, MaxDrawdown: 0.22, Scores: scores, ParamPack: paramPack},
		{ID: newID("gene"), Role: "challenger", ScoreTotal: 0.109, MaxDrawdown: 0.24, Scores: candidateScores, ParamPack: paramPack},
	}
	return s.db.Create(&records).Error
}
