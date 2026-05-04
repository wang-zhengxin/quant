package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"quantsaas/internal/saas/api"
	"quantsaas/internal/saas/auth"
	"quantsaas/internal/saas/cache"
	"quantsaas/internal/saas/config"
	"quantsaas/internal/saas/engine"
	"quantsaas/internal/saas/logging"
	"quantsaas/internal/saas/store"
	"quantsaas/internal/saas/ws"
)

func main() {
	configPath := flag.String("config", "config.example.yaml", "path to config yaml")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	logger, err := logging.New(cfg.AppRole)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	db, err := store.Open(cfg.Database.DSN)
	if err != nil {
		logger.Fatal("open database", zap.Error(err))
	}

	redisClient := cache.New(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err := redisClient.Ping(context.Background()); err != nil {
		logger.Warn("redis unavailable; continuing with database-backed APIs", zap.Error(err))
	}
	defer redisClient.Close()

	jwtManager := auth.NewManager(cfg.JWT.Secret, cfg.JWT.Issuer, time.Duration(cfg.JWT.ExpiresHours)*time.Hour)
	hub := ws.NewHub(db, jwtManager, logger)

	var scheduler *engine.Scheduler
	if cfg.Engine.Enabled {
		scheduler, err = engine.NewScheduler(db, engine.Config{Enabled: cfg.Engine.Enabled, CronSpec: cfg.Engine.CronSpec, BarIntervalSeconds: cfg.Engine.BarIntervalSeconds, SeedBars: cfg.Engine.SeedBars}, logger, hub)
		if err != nil {
			logger.Fatal("create engine scheduler", zap.Error(err))
		}
		scheduler.Start()
	}

	server := api.NewServer(cfg, db, redisClient, jwtManager, logger, hub)
	httpServer := &http.Server{Addr: cfg.Addr(), Handler: server.Router()}

	go func() {
		logger.Info("starting saas server", zap.String("addr", cfg.Addr()), zap.String("role", cfg.AppRole))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if scheduler != nil {
		scheduler.Stop(ctx)
	}
	if err := hub.Close(ctx); err != nil {
		logger.Error("hub shutdown failed", zap.Error(err))
	}
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", zap.Error(err))
	}
}
