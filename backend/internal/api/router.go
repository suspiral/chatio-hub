package api

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/middleware"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/service"
	"chatio-hub/backend/internal/websocket"
)

type RouterConfig struct {
	App           config.AppConfig
	CORS          config.CORSConfig
	AdminToken    string
	EncryptionKey string
	Postgres      *pgxpool.Pool
	Redis         *redis.Client
	WSHub         *websocket.Hub
}

func NewRouter(cfg RouterConfig) *gin.Engine {
	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.CORS(cfg.CORS))

	systemHandler := NewSystemHandler(SystemHandlerConfig{
		App:      cfg.App,
		Postgres: cfg.Postgres,
		Redis:    cfg.Redis,
	})
	repos := repository.New(cfg.Postgres, cfg.EncryptionKey)
	services := service.NewContainer(service.ContainerConfig{
		Repos: repos,
		Redis: cfg.Redis,
	})
	widgetHandler := NewWidgetHandler(services.Widget)
	adminHandler := NewAdminHandler(services.Admin)

	wsHub := cfg.WSHub
	if wsHub == nil {
		wsHub = websocket.NewHub()
		go wsHub.Run()
		go wsHub.SubscribeToMessagePush(context.Background(), cfg.Redis)
	}

	apiGroup := router.Group("/api")
	{
		// System routes are intentionally public for Docker and deployment probes.
		system := apiGroup.Group("/system")
		{
			system.GET("/health", systemHandler.Health)
			system.GET("/ready", systemHandler.Ready)
		}
		// Widget routes are the customer-facing surface used by the embedded chat client.
		widget := apiGroup.Group("/widget")
		{
			widget.GET("/config", widgetHandler.GetConfig)
			widget.POST("/conversations", widgetHandler.CreateConversation)
			widget.POST("/messages", widgetHandler.CreateMessage)
			widget.GET("/conversations/:conversation_id/messages", widgetHandler.ListMessages)
			widget.GET("/ws/:conversation_id", websocket.HandleWebSocket(wsHub, cfg.CORS.AllowedOrigins))
		}
		// Admin routes require the shared admin token until a real auth layer is added.
		admin := apiGroup.Group("/admin")
		admin.Use(middleware.AdminToken(cfg.AdminToken))
		{
			admin.GET("/faqs", adminHandler.ListFAQs)
			admin.POST("/faqs", adminHandler.CreateFAQ)
			admin.PUT("/faqs/:faq_id", adminHandler.UpdateFAQ)
			admin.DELETE("/faqs/:faq_id", adminHandler.DeleteFAQ)

			admin.GET("/conversations", adminHandler.ListConversations)
			admin.GET("/conversations/:conversation_id/messages", adminHandler.ListConversationMessages)
			admin.POST("/conversations/:conversation_id/messages", adminHandler.SendMessage)
			admin.PATCH("/conversations/:conversation_id", adminHandler.UpdateConversation)
			admin.POST("/conversations/:conversation_id/accept-handoff", adminHandler.AcceptHandoff)

			admin.GET("/tickets", adminHandler.ListTickets)
			admin.GET("/tickets/:ticket_id", adminHandler.GetTicket)
			admin.POST("/tickets", adminHandler.CreateTicket)
			admin.PATCH("/tickets/:ticket_id", adminHandler.UpdateTicket)
			admin.POST("/tickets/:ticket_id/resolve", adminHandler.ResolveTicket)

			admin.GET("/api-logs", adminHandler.ListAPILogs)
			admin.GET("/widget-settings", adminHandler.GetWidgetSettings)
			admin.PUT("/widget-settings", adminHandler.UpdateWidgetSettings)
			admin.GET("/ai-provider-settings", adminHandler.GetAIProviderSettings)
			admin.PUT("/ai-provider-settings", adminHandler.UpdateAIProviderSettings)
			admin.POST("/ai-provider-settings/test", adminHandler.TestAIProvider)
			admin.DELETE("/ai-provider-settings/:id", adminHandler.DeleteAIProviderSettings)
		}
	}

	return router
}
