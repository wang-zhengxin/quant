package engine

import (
	"context"
	"sync"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Scheduler struct {
	cron   *cron.Cron
	ticker *Ticker
	logger *zap.Logger
	wg     sync.WaitGroup
}

func NewScheduler(db *gorm.DB, cfg Config, logger *zap.Logger, dispatchers ...Dispatcher) (*Scheduler, error) {
	cfg = cfg.normalized()
	ticker := NewTicker(db, cfg, logger, dispatchers...)
	scheduler := &Scheduler{
		cron:   cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger))),
		ticker: ticker,
		logger: logger,
	}
	if _, err := scheduler.cron.AddFunc(cfg.CronSpec, func() {
		scheduler.wg.Add(1)
		defer scheduler.wg.Done()
		if err := ticker.TickAll(context.Background()); err != nil {
			logger.Warn("engine tick failed", zap.Error(err))
		}
	}); err != nil {
		return nil, err
	}
	return scheduler, nil
}

func (s *Scheduler) Start() {
	s.cron.Start()
	s.logger.Info("engine scheduler started")
}

func (s *Scheduler) Stop(ctx context.Context) {
	cronCtx := s.cron.Stop()
	select {
	case <-cronCtx.Done():
	case <-ctx.Done():
	}
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	s.logger.Info("engine scheduler stopped")
}

func (s *Scheduler) Ticker() *Ticker {
	return s.ticker
}
