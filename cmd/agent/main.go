package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	agentconfig "quantsaas/internal/agent/config"
	"quantsaas/internal/agent/exchange"
	agentwsclient "quantsaas/internal/agent/ws"
	"quantsaas/internal/saas/logging"
)

func main() {
	configPath := flag.String("config", "config.agent.yaml", "path to local agent config yaml")
	flag.Parse()

	cfg, err := agentconfig.Load(*configPath)
	if err != nil {
		panic(err)
	}
	logger, err := logging.New("lab")
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	adapter := exchange.NewSimulated(cfg.Exchange.InitialUSDT, cfg.Exchange.InitialBTC, cfg.Exchange.SimulatedPrice)
	client := agentwsclient.NewClient(cfg, adapter, logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := client.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatal("agent stopped", zap.Error(err))
	}
}
