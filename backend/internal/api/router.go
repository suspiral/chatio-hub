package api

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/middleware"
	"chatio-hub/backend/internal/realtime"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/service"
)

type RouterConfig struct {
	App           config.AppConfig
	CORS          config.CORSConfig
	AdminToken    string
	EncryptionKey string
	Postgres      *pgxpool.Pool
	Redis         *redis.Client
	Embedder      embedding.Embedder
	SSEBroker     *realtime.Broker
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

	// Initialize rate limiter
	rateLimiter := middleware.NewRateLimiter(cfg.Redis)

	// Initialize origin validator for widget endpoints
	originValidator := middleware.NewSiteOriginValidator(func(ctx context.Context, siteKey string) ([]string, error) {
		settings, err := repos.GetWidgetSettings(ctx, siteKey)
		if err != nil {
			return nil, err
		}
		return settings.AllowedOrigins, nil
	})

	// Initialize SSE broker if not provided
	sseBroker := cfg.SSEBroker
	if sseBroker == nil {
		sseBroker = realtime.NewBroker(cfg.Redis)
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
		widget.Use(middleware.BodySizeLimit())
		{
			widget.GET("/config", widgetHandler.GetConfig)
			widget.POST("/conversations",
				originValidator.ValidateOrigin(),
				rateLimiter.ConversationRateLimit(),
				widgetHandler.CreateConversation)
			widget.POST("/messages",
				originValidator.ValidateOrigin(),
				middleware.MessageContentLimit("widget"),
				rateLimiter.MessageRateLimit("widget"),
				widgetHandler.CreateMessage)
			widget.GET("/conversations/:conversation_id/messages", widgetHandler.ListMessages)

			// Widget SSE endpoint - requires X-Chatio-Site-Key and X-Chatio-Visitor-ID headers
			widget.GET("/conversations/:conversation_id/events",
				originValidator.ValidateOrigin(),
				rateLimiter.SSEConcurrencyLimit("widget"),
				realtime.WidgetSSEAuth(func(ctx context.Context, id string) (conv struct {
					VisitorID string
					SiteKey   string
				}, err error) {
					c, err := repos.GetConversation(ctx, id)
					if err != nil {
						return conv, err
					}
					conv.VisitorID = c.VisitorID
					conv.SiteKey = c.SiteKey
					return conv, nil
				}),
				func(c *gin.Context) {
					conversationID := c.Param("conversation_id")
					lastEventID := c.GetHeader("Last-Event-ID")
					realtime.HandleSSE(sseBroker, repos, conversationID, "widget", lastEventID)(c)
				},
			)
		}

		// Admin SSE endpoint - requires X-Admin-Token header
		apiGroup.GET("/admin/conversations/:conversation_id/events",
			rateLimiter.SSEConcurrencyLimit("admin"),
			realtime.AdminSSEAuth(cfg.AdminToken),
			func(c *gin.Context) {
				conversationID := c.Param("conversation_id")
				lastEventID := c.GetHeader("Last-Event-ID")
				realtime.HandleSSE(sseBroker, repos, conversationID, "admin", lastEventID)(c)
			},
		)

		// Admin routes require the shared admin token until a real auth layer is added.
		admin := apiGroup.Group("/admin")
		admin.Use(middleware.AdminToken(cfg.AdminToken))
		admin.Use(middleware.BodySizeLimit())
		{
			admin.GET("/conversations", adminHandler.ListConversations)
			admin.GET("/conversations/:conversation_id/messages", adminHandler.ListConversationMessages)
			admin.POST("/conversations/:conversation_id/messages",
				middleware.MessageContentLimit("admin"),
				rateLimiter.MessageRateLimit("admin"),
				adminHandler.SendMessage)
			admin.PATCH("/conversations/:conversation_id", adminHandler.UpdateConversation)
			admin.POST("/conversations/:conversation_id/accept-handoff", adminHandler.AcceptHandoff)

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
