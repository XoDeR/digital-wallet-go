package router

import (
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/handler"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/middleware"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Health     *handler.HealthHandler
	Auth       *handler.AuthHandler
	Wallets    *handler.WalletHandler
	Transfers  *handler.TransferHandler
	Webhooks   *handler.WebhookHandler
	Fx         *handler.FxHandler
	Admin      *handler.AdminHandler
	Support    *handler.SupportHandler
	Statements *handler.StatementHandler
	AuthMW     *middleware.AuthMiddleware
	IdemMW     *middleware.IdempotencyMiddleware
}

func NewEngine(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestLogger())

	api := r.Group("/api/v1")
	{
		api.GET("/health", deps.Health.Health)

		auth := api.Group("/auth")
		{
			auth.POST("/register", deps.Auth.Register)
			auth.POST("/login", deps.Auth.Login)
			auth.POST("/refresh", deps.Auth.Refresh)
			auth.POST("/logout", deps.Auth.Logout)
		}

		api.POST("/webhooks/payments", deps.Webhooks.Payments)

		wallets := api.Group("/wallets")
		wallets.Use(deps.AuthMW.RequireAuth())
		{
			wallets.POST("", deps.Wallets.Create)
			wallets.GET("", deps.Wallets.List)
			wallets.GET("/:id", deps.Wallets.Get)
			wallets.GET("/:id/transactions", deps.Wallets.ListTransactions)
			wallets.GET("/:id/statement.pdf", deps.Statements.Download)
		}

		transfers := api.Group("/transfers")
		transfers.Use(deps.AuthMW.RequireAuth())
		transfers.Use(deps.IdemMW.Require("transfers"))
		{
			transfers.POST("", deps.Transfers.Create)
		}

		fx := api.Group("/fx")
		fx.Use(deps.AuthMW.RequireAuth())
		{
			fx.GET("/rates", deps.Fx.List)
		}

		support := api.Group("/support")
		support.Use(deps.AuthMW.RequireAuth())
		support.Use(deps.AuthMW.RequireRoles(entity.RoleSupport, entity.RoleAdmin))
		{
			support.GET("/users", deps.Support.ListUsers)
			support.GET("/users/:id", deps.Support.GetUser)
			support.GET("/users/:id/wallets", deps.Support.ListUserWallets)
			support.GET("/wallets/:id", deps.Support.GetWallet)
			support.GET("/wallets/:id/transactions", deps.Support.ListWalletTxns)
			support.GET("/transactions/:id", deps.Support.GetTransaction)
			support.GET("/webhooks/events", deps.Support.ListWebhooks)
			support.GET("/suspicious-events", deps.Support.ListSuspicious)
			support.GET("/reconciliation/runs", deps.Support.ListRecon)
		}

		admin := api.Group("/admin")
		admin.Use(deps.AuthMW.RequireAuth())
		admin.Use(deps.AuthMW.RequireRoles(entity.RoleAdmin))
		{
			admin.PUT("/fx/rates", deps.Fx.Upsert)
			admin.POST("/refunds", deps.IdemMW.Require("refunds"), deps.Admin.Refund)
			admin.POST("/wallets/:id/freeze", deps.Admin.Freeze)
			admin.POST("/wallets/:id/unfreeze", deps.Admin.Unfreeze)
			admin.GET("/reconciliation/runs", deps.Admin.ListRecon)
			admin.POST("/reconciliation/runs", deps.Admin.RunRecon)
		}
	}

	return r
}
