package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/config"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/pkg/logger"
	"github.com/XoDeR/digital-wallet-go/pkg/migration"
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

	migrator := migration.NewManager(db, "migrations")
	if err := migrator.Migrate(context.Background()); err != nil {
		logger.Fatal("migration failed", slog.Any("error", err))
	}
	logger.Info("migrations applied successfully")
}
