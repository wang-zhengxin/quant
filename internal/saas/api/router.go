package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"quantsaas/internal/saas/auth"
	"quantsaas/internal/saas/cache"
	"quantsaas/internal/saas/config"
	"quantsaas/internal/saas/ws"
)

type Server struct {
	cfg        *config.Config
	db         *gorm.DB
	cache      *cache.Client
	jwtManager *auth.Manager
	logger     *zap.Logger
	hub        *ws.Hub
}

func NewServer(cfg *config.Config, db *gorm.DB, cacheClient *cache.Client, jwtManager *auth.Manager, logger *zap.Logger, hub *ws.Hub) *Server {
	return &Server{cfg: cfg, db: db, cache: cacheClient, jwtManager: jwtManager, logger: logger, hub: hub}
}

func (s *Server) Router() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(s.logMiddleware())
	if s.hub != nil {
		router.GET("/ws/agent", gin.WrapF(s.hub.HandleConnection))
	}

	api := router.Group("/api/v1")
	api.POST("/auth/register", s.register)
	api.POST("/auth/login", s.login)
	api.GET("/system/status", s.systemStatus)

	protected := api.Group("")
	protected.Use(s.authMiddleware())
	protected.GET("/auth/me", s.me)
	protected.GET("/instances", s.listInstances)
	protected.POST("/instances", s.createInstance)
	protected.POST("/instances/:id/start", s.startInstance)
	protected.POST("/instances/:id/stop", s.stopInstance)
	protected.DELETE("/instances/:id", s.deleteInstance)
	protected.GET("/dashboard/equity-snapshots", s.equitySnapshots)
	protected.GET("/evolution/tasks", s.listEvolutionTasks)
	protected.POST("/evolution/tasks", s.startEvolutionTask)
	protected.GET("/evolution/genomes", s.listGenomes)
	protected.POST("/evolution/tasks/:id/promote", s.promoteGenome)
	protected.POST("/backtests", s.startBacktest)
	protected.GET("/backtests/:id", s.getBacktest)

	return router
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "missing bearer token"})
			return
		}
		claims, err := s.jwtManager.Parse(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid token"})
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

func (s *Server) logMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			s.logger.Warn("request errors", zap.String("path", c.Request.URL.Path), zap.Strings("errors", c.Errors.Errors()))
		}
	}
}

func currentUserID(c *gin.Context) string {
	value, _ := c.Get("user_id")
	userID, _ := value.(string)
	return userID
}
