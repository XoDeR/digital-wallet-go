package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/config"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/pkg/logger"
	"github.com/robfig/cron/v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Init(logger.Config{
		Level:  cfg.Logging.Level,
		Format: cfg.Logging.Format,
	})

	db, err := database.NewPostgresConnection(&cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", slog.Any("error", err))
	}
	defer db.Close()

	schedule := cfg.Worker.ReconciliationCron
	if schedule == "" {
		schedule = "0 2 * * *"
	}

	c := cron.New()
	_, err = c.AddFunc(schedule, func() {
		logger.Info("reconciliation tick (not yet implemented)")
		_ = db
	})
	if err != nil {
		logger.Fatal("invalid reconciliation cron", slog.Any("error", err))
	}

	c.Start()
	logger.Info("worker started", slog.String("reconciliation_cron", schedule))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx := c.Stop()
	<-ctx.Done()
	logger.Info("worker stopped")
}
