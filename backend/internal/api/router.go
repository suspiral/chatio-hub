package api

import (
	"context"
	"crypto/subtle"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/embedding"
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
	Embedder      embedding.Embedder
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
		Repos:    repos,
		Redis:    cfg.Redis,
		Embedder: cfg.Embedder,
	})
	widgetHandler := NewWidgetHandler(services.Widget)
	adminHandler := NewAdminHandler(services.Admin)
	knowledgeHandler := NewKnowledgeHandler(services.Knowledge)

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
			// Widget WS: the visitor proves they own the conversation by passing
			// visitor_id and site_key as query params (browsers can't set headers
			// on the WS handshake). The handler checks BOTH fields match.
			widget.GET("/ws/:conversation_id", websocket.HandleWebSocket(wsHub, cfg.CORS.AllowedOrigins, func(c *gin.Context, conversationID string) bool {
				visitorID := c.Query("visitor_id")
				siteKey := c.Query("site_key")
				if visitorID == "" || siteKey == "" {
					return false
				}
				conv, err := repos.GetConversation(c.Request.Context(), conversationID)
				if err != nil {
					return false
				}
				return conv.VisitorID == visitorID && conv.SiteKey == siteKey
			}, websocket.ClientTypeWidget))
		}
		// Admin WS is registered outside the admin middleware group because the
		// browser WS handshake cannot carry an Authorization header; the token is
		// passed as a query param and checked here with constant-time comparison.
		apiGroup.GET("/admin/ws/:conversation_id", websocket.HandleWebSocket(wsHub, cfg.CORS.AllowedOrigins, func(c *gin.Context, _ string) bool {
			token := c.Query("token")
			if token == "" || cfg.AdminToken == "" {
				return false
			}
			return subtle.ConstantTimeCompare([]byte(token), []byte(cfg.AdminToken)) == 1
		}, websocket.ClientTypeAdmin))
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

			// Knowledge base: documents split into chunks for RAG retrieval.
			admin.GET("/knowledge/documents", knowledgeHandler.ListDocuments)
			admin.POST("/knowledge/documents", knowledgeHandler.CreateDocument)
			admin.GET("/knowledge/documents/:id", knowledgeHandler.GetDocument)
			admin.DELETE("/knowledge/documents/:id", knowledgeHandler.DeleteDocument)
			admin.POST("/knowledge/documents/:id/reindex", knowledgeHandler.ReindexDocument)
			admin.GET("/knowledge/documents/:id/chunks", knowledgeHandler.ListChunks)
			admin.GET("/knowledge/search", adminHandler.SearchKnowledge)
		}
	}

	return router
}
