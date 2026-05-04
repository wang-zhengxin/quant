package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"quantsaas/internal/saas/store"
)

type createInstanceRequest struct {
	Name                string  `json:"name" binding:"required"`
	TemplateID          string  `json:"templateId" binding:"required"`
	Symbol              string  `json:"symbol" binding:"required"`
	InitialCapital      float64 `json:"initialCapital" binding:"required"`
	MonthlyContribution float64 `json:"monthlyContribution"`
	SealedAssets        float64 `json:"sealedAssets"`
	RiskPreference      float64 `json:"riskPreference"`
}

func (s *Server) listInstances(c *gin.Context) {
	var instances []store.StrategyInstance
	if err := s.db.Preload("Template").Where("user_id = ?", currentUserID(c)).Order("created_at desc").Find(&instances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "读取实例失败"})
		return
	}
	dtos := make([]StrategyInstanceDTO, 0, len(instances))
	for _, instance := range instances {
		dtos = append(dtos, toInstanceDTO(instance))
	}
	c.JSON(http.StatusOK, dtos)
}

func (s *Server) createInstance(c *gin.Context) {
	var req createInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "实例参数不完整"})
		return
	}

	var template store.StrategyTemplate
	if err := s.db.First(&template, "id = ?", req.TemplateID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "策略模板不存在"})
		return
	}

	now := time.Now().UTC()
	instance := store.StrategyInstance{
		ID:               newID("inst"),
		UserID:           currentUserID(c),
		TemplateID:       template.ID,
		Name:             req.Name,
		Symbol:           req.Symbol,
		Status:           "stopped",
		TotalAssets:      req.InitialCapital,
		LongTermPosition: 0,
		ActivePosition:   0,
		AvailableFunds:   req.InitialCapital,
		SealedAssets:     req.SealedAssets,
		LastDecisionAt:   now,
		Template:         template,
	}
	if err := s.db.Create(&instance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "创建实例失败"})
		return
	}
	if err := store.EnsurePortfolioState(s.db, instance); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "初始化组合状态失败"})
		return
	}
	if err := store.EnsureRuntimeState(s.db, instance.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "初始化运行状态失败"})
		return
	}
	if err := store.SeedEquitySnapshots(s.db, instance); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "初始化净值曲线失败"})
		return
	}
	c.JSON(http.StatusOK, toInstanceDTO(instance))
}

func (s *Server) startInstance(c *gin.Context) {
	instance, ok := s.findOwnedInstance(c)
	if !ok {
		return
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := store.LockUserInstances(tx, currentUserID(c)); err != nil {
			return err
		}
		hasOther, err := store.HasOtherRunningInstanceForUser(tx, currentUserID(c), instance.ID)
		if err != nil {
			return err
		}
		if hasOther {
			return gorm.ErrDuplicatedKey
		}
		if err := store.EnsurePortfolioState(tx, instance); err != nil {
			return err
		}
		if err := store.EnsureRuntimeState(tx, instance.ID); err != nil {
			return err
		}
		if err := store.SeedKLines(tx, instance.Symbol, store.IntervalOneMinute, 60); err != nil {
			return err
		}
		return tx.Model(&store.StrategyInstance{}).Where("id = ? AND user_id = ?", instance.ID, currentUserID(c)).Update("status", "running").Error
	}); err != nil {
		if err == gorm.ErrDuplicatedKey {
			c.JSON(http.StatusConflict, gin.H{"message": "当前阶段每个用户只能运行一个实例"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "启动实例失败"})
		return
	}
	instance.Status = "running"
	c.JSON(http.StatusOK, toInstanceDTO(instance))
}

func (s *Server) stopInstance(c *gin.Context) {
	s.updateInstanceStatus(c, "stopped")
}

func (s *Server) updateInstanceStatus(c *gin.Context, status string) {
	instance, ok := s.findOwnedInstance(c)
	if !ok {
		return
	}
	instance.Status = status
	if err := s.db.Save(&instance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "更新实例状态失败"})
		return
	}
	c.JSON(http.StatusOK, toInstanceDTO(instance))
}

func (s *Server) deleteInstance(c *gin.Context) {
	instance, ok := s.findOwnedInstance(c)
	if !ok {
		return
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("instance_id = ?", instance.ID).Delete(&store.EquitySnapshot{}).Error; err != nil {
			return err
		}
		if err := tx.Where("instance_id = ?", instance.ID).Delete(&store.PortfolioState{}).Error; err != nil {
			return err
		}
		if err := tx.Where("instance_id = ?", instance.ID).Delete(&store.StrategyRuntimeState{}).Error; err != nil {
			return err
		}
		if err := tx.Where("instance_id = ?", instance.ID).Delete(&store.SpotLot{}).Error; err != nil {
			return err
		}
		if err := tx.Where("instance_id = ?", instance.ID).Delete(&store.SpotExecution{}).Error; err != nil {
			return err
		}
		if err := tx.Where("instance_id = ?", instance.ID).Delete(&store.TradeRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&instance).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "删除实例失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) findOwnedInstance(c *gin.Context) (store.StrategyInstance, bool) {
	var instance store.StrategyInstance
	if err := s.db.Preload("Template").Where("id = ? AND user_id = ?", c.Param("id"), currentUserID(c)).First(&instance).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "实例不存在"})
		return store.StrategyInstance{}, false
	}
	return instance, true
}
