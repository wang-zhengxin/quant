package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"quantsaas/internal/saas/store"
)

func (s *Server) equitySnapshots(c *gin.Context) {
	instanceID := c.Query("instance_id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "instance_id is required"})
		return
	}

	var instance store.StrategyInstance
	if err := s.db.Where("id = ? AND user_id = ?", instanceID, currentUserID(c)).First(&instance).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "实例不存在"})
		return
	}

	days := 30
	switch c.DefaultQuery("range", "30d") {
	case "7d":
		days = 7
	case "30d":
		days = 30
	case "90d":
		days = 90
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "range must be 7d, 30d, or 90d"})
		return
	}

	var snapshots []store.EquitySnapshot
	start := time.Now().UTC().AddDate(0, 0, -days)
	if err := s.db.Where("instance_id = ? AND time >= ?", instanceID, start).Order("time asc").Find(&snapshots).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "读取净值曲线失败"})
		return
	}
	dtos := make([]EquitySnapshotDTO, 0, len(snapshots))
	for _, snapshot := range snapshots {
		dtos = append(dtos, toEquitySnapshotDTO(snapshot))
	}
	c.JSON(http.StatusOK, dtos)
}
