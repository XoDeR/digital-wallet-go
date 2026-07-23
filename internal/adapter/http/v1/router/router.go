package router

import (
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/handler"
	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/middleware"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	Wallets   *handler.WalletHandler
	Transfers *handler.TransferHandler
	Webhooks  *handler.WebhookHandler
	Fx        *handler.FxHandler
	AuthMW    *middleware.AuthMiddleware
	IdemMW    *middleware.IdempotencyMiddleware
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

		admin := api.Group("/admin")
		admin.Use(deps.AuthMW.RequireAuth())
		admin.Use(deps.AuthMW.RequireRoles(entity.RoleAdmin))
		{
			admin.PUT("/fx/rates", deps.Fx.Upsert)
		}
	}

	return r
}
