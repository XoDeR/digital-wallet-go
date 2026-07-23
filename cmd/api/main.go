package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/handler"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/middleware"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/router"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/repository/postgres"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/config"
	"github.com/XoDeR/digital-wallet-go/internal/infrastructure/database"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	jwtpkg "github.com/XoDeR/digital-wallet-go/pkg/jwt"
	"github.com/XoDeR/digital-wallet-go/pkg/logger"
	"github.com/XoDeR/digital-wallet-go/pkg/migration"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	logFormat := cfg.Logging.Format
	if logFormat == "" {
		if cfg.App.Environment == "production" {
			logFormat = "json"
		} else {
			logFormat = "text"
		}
	}
	logLevel := cfg.Logging.Level
	if logLevel == "" {
		logLevel = "info"
	}
	logger.Init(logger.Config{
		Level:     logLevel,
		Format:    logFormat,
		AddSource: cfg.App.Environment == "development",
	})

	logger.Info("starting API",
		slog.String("environment", cfg.App.Environment),
		slog.String("version", cfg.App.Version),
	)

	db, err := database.NewPostgresConnection(&cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", slog.Any("error", err))
	}
	defer db.Close()

	migrator := migration.NewManager(db, "migrations")
	if err := migrator.Migrate(context.Background()); err != nil {
		logger.Fatal("failed to run migrations", slog.Any("error", err))
	}

	txManager := database.NewTransactionManager(db)
	userRepo := postgres.NewUserRepository(db)
	refreshRepo := postgres.NewRefreshTokenRepository(db)
	walletRepo := postgres.NewWalletRepository(db)
	accountRepo := postgres.NewLedgerAccountRepository(db)
	ledgerRepo := postgres.NewLedgerRepository(db)
	fxRepo := postgres.NewFxRateRepository(db)
	idemRepo := postgres.NewIdempotencyRepository(db)
	webhookRepo := postgres.NewWebhookEventRepository(db)
	webhookListRepo := postgres.NewWebhookListRepository(db)
	reconRepo := postgres.NewReconciliationRepository(db)
	rateRepo := postgres.NewRateLimitRepository(db)
	suspRepo := postgres.NewSuspiciousEventRepository(db)

	jwtManager := jwtpkg.NewManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenDuration,
		cfg.JWT.RefreshTokenDuration,
		cfg.JWT.Issuer,
	)

	limitsUC := usecase.NewRateLimitUseCase(rateRepo, suspRepo)
	authUC := usecase.NewAuthUseCase(userRepo, refreshRepo, jwtManager, txManager)
	walletUC := usecase.NewWalletUseCase(walletRepo, accountRepo, ledgerRepo, txManager)
	transferUC := usecase.NewTransferUseCase(walletRepo, accountRepo, ledgerRepo, fxRepo, txManager)
	paymentUC := usecase.NewPaymentWebhookUseCase(webhookRepo, walletRepo, accountRepo, ledgerRepo, txManager)
	fxUC := usecase.NewFxUseCase(fxRepo)
	adminUC := usecase.NewAdminUseCase(walletRepo, accountRepo, ledgerRepo, reconRepo, txManager)
	supportUC := usecase.NewSupportUseCase(userRepo, walletRepo, accountRepo, ledgerRepo, reconRepo, suspRepo, webhookListRepo, walletUC)
	statementUC := usecase.NewStatementUseCase(walletRepo, accountRepo, ledgerRepo)

	if err := bootstrapAdmin(context.Background(), userRepo, cfg); err != nil {
		logger.Fatal("failed to bootstrap admin", slog.Any("error", err))
	}

	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	authMW := middleware.NewAuthMiddleware(jwtManager)
	idemMW := middleware.NewIdempotencyMiddleware(idemRepo)
	engine := router.NewEngine(router.Dependencies{
		Health:     handler.NewHealthHandler(),
		Auth:       handler.NewAuthHandler(authUC, limitsUC),
		Wallets:    handler.NewWalletHandler(walletUC),
		Transfers:  handler.NewTransferHandler(transferUC, limitsUC),
		Webhooks:   handler.NewWebhookHandler(paymentUC, cfg.Webhook.HMACSecret, limitsUC),
		Fx:         handler.NewFxHandler(fxUC),
		Admin:      handler.NewAdminHandler(adminUC),
		Support:    handler.NewSupportHandler(supportUC),
		Statements: handler.NewStatementHandler(statementUC),
		AuthMW:     authMW,
		IdemMW:     idemMW,
	})

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		logger.Info("HTTP server listening", slog.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", slog.Any("error", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server shutdown error", slog.Any("error", err))
	}
	logger.Info("server stopped")
}

func bootstrapAdmin(ctx context.Context, users *postgres.UserRepository, cfg *config.AppConfig) error {
	if cfg.Admin.Email == "" || cfg.Admin.Password == "" {
		return nil
	}
	_, err := users.GetByEmail(ctx, cfg.Admin.Email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, entity.ErrNotFound) {
		return err
	}
	hash, err := usecase.HashPassword(cfg.Admin.Password)
	if err != nil {
		return err
	}
	admin, err := entity.NewUser(cfg.Admin.Email, hash, entity.RoleAdmin)
	if err != nil {
		return err
	}
	return users.Create(ctx, admin)
}
