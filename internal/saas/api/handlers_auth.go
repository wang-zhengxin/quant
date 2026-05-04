package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"quantsaas/internal/saas/auth"
	"quantsaas/internal/saas/store"
)

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (s *Server) register(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "邮箱或密码格式不正确"})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "创建账户失败"})
		return
	}

	user := store.User{ID: newID("user"), Email: req.Email, PasswordHash: passwordHash, Role: "lab"}
	if err := s.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "该邮箱已注册"})
		return
	}
	s.respondAuth(c, user)
}

func (s *Server) login(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "邮箱或密码格式不正确"})
		return
	}

	var user store.User
	if err := s.db.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "邮箱或密码错误"})
		return
	}
	if !auth.VerifyPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "邮箱或密码错误"})
		return
	}
	s.respondAuth(c, user)
}

func (s *Server) me(c *gin.Context) {
	var user store.User
	if err := s.db.First(&user, "id = ?", currentUserID(c)).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "登录已过期，请重新登录"})
		return
	}
	c.JSON(http.StatusOK, toUserDTO(user))
}

func (s *Server) respondAuth(c *gin.Context, user store.User) {
	token, err := s.jwtManager.Create(user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "创建登录态失败"})
		return
	}
	c.JSON(http.StatusOK, AuthResponse{Token: token, User: toUserDTO(user)})
}

func (s *Server) systemStatus(c *gin.Context) {
	var runtime store.SystemRuntime
	if err := s.db.First(&runtime, "id = ?", "default").Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			runtime = store.SystemRuntime{ID: "default", EngineStatus: "paused", LastHeartbeatAt: time.Now().UTC(), AgentVersion: "unavailable"}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "读取系统状态失败"})
			return
		}
	}
	status := toSystemStatusDTO(runtime)
	if claims := s.optionalClaims(c); claims != nil {
		agentRuntime, err := store.GetAgentRuntime(s.db, claims.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "读取系统状态失败"})
			return
		}
		if agentRuntime.UserID != "" {
			status.APIConfigured = agentRuntime.APIConfigured
			status.AgentOnline = agentRuntime.AgentOnline
			status.AgentVersion = agentRuntime.AgentVersion
			status.LastHeartbeat = agentRuntime.LastHeartbeatAt.Format(time.RFC3339)
		}
	}
	c.JSON(http.StatusOK, status)
}

func (s *Server) optionalClaims(c *gin.Context) *auth.Claims {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return nil
	}
	claims, err := s.jwtManager.Parse(strings.TrimPrefix(header, "Bearer "))
	if err != nil {
		return nil
	}
	return claims
}
