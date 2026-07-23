package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/repository/postgres"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/config"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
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

	txManager := database.NewTransactionManager(db)
	walletRepo := postgres.NewWalletRepository(db)
	accountRepo := postgres.NewLedgerAccountRepository(db)
	ledgerRepo := postgres.NewLedgerRepository(db)
	reconRepo := postgres.NewReconciliationRepository(db)
	adminUC := usecase.NewAdminUseCase(walletRepo, accountRepo, ledgerRepo, reconRepo, txManager)

	schedule := cfg.Worker.ReconciliationCron
	if schedule == "" {
		schedule = "0 2 * * *"
	}

	c := cron.New()
	_, err = c.AddFunc(schedule, func() {
		run, err := adminUC.RunReconciliation(context.Background())
		if err != nil {
			logger.Error("reconciliation failed", slog.Any("error", err))
			return
		}
		logger.Info("reconciliation completed",
			slog.String("status", string(run.Status)),
			slog.Int64("imbalance", run.Imbalance),
			slog.String("id", run.ID.String()),
		)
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
