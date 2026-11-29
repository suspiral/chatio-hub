package api

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/middleware"
	"chatio-hub/backend/internal/realtime"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/service"
)

type RouterConfig struct {
	App              config.AppConfig
	CORS             config.CORSConfig
	AdminToken       string
	Postgres         *pgxpool.Pool
	Redis            *redis.Client
	Repository       *repository.Repository
	WidgetService    *service.WidgetService
	AdminService     *service.AdminService
	KnowledgeService *service.KnowledgeService
	SSEBroker        *realtime.Broker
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

	repos := cfg.Repository
	widgetHandler := NewWidgetHandler(cfg.WidgetService)
	adminHandler := NewAdminHandler(cfg.AdminService)
	knowledgeHandler := NewKnowledgeHandler(cfg.KnowledgeService)

	// 初始化限流器
	rateLimiter := middleware.NewRateLimiter(cfg.Redis)

	// 初始化 Widget 接口的来源校验器
	originValidator := middleware.NewSiteOriginValidator(func(ctx context.Context, siteKey string) ([]string, error) {
		settings, err := repos.GetWidgetSettings(ctx, siteKey)
		if err != nil {
			return nil, err
		}
		return settings.AllowedOrigins, nil
	})

	// SSE Broker 由 Server 入口创建并负责关闭
	sseBroker := cfg.SSEBroker

	apiGroup := router.Group("/api")
	{
		// 系统路由故意设为公开，供 Docker 和部署探针使用
		system := apiGroup.Group("/system")
		{
			system.GET("/health", systemHandler.Health)
			system.GET("/ready", systemHandler.Ready)
		}
		// Widget 路由是面向客户的嵌入式聊天客户端界面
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

			// Widget SSE 端点 - 需要 X-Chatio-Site-Key 和 X-Chatio-Visitor-ID 请求头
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

		// Admin SSE 端点 - 先校验管理员令牌，再计入并发连接限额
		apiGroup.GET("/admin/conversations/:conversation_id/events",
			realtime.AdminSSEAuth(cfg.AdminToken),
			rateLimiter.SSEConcurrencyLimit("admin"),
			func(c *gin.Context) {
				conversationID := c.Param("conversation_id")
				lastEventID := c.GetHeader("Last-Event-ID")
				realtime.HandleSSE(sseBroker, repos, conversationID, "admin", lastEventID)(c)
			},
		)

		// Admin 路由需要共享管理员令牌，直到添加真正的认证层
		admin := apiGroup.Group("/admin")
		admin.Use(middleware.AdminToken(cfg.AdminToken))
		{
			// 知识库文档上传允许更大的 Markdown 内容，单独使用 2MB 上限
			admin.POST("/knowledge/documents",
				middleware.BodySizeLimitBytes(middleware.MaxKnowledgeBodySize),
				knowledgeHandler.CreateDocument)

			standardAdmin := admin.Group("")
			standardAdmin.Use(middleware.BodySizeLimit())
			{
				standardAdmin.GET("/conversations", adminHandler.ListConversations)
				standardAdmin.GET("/conversations/:conversation_id/messages", adminHandler.ListConversationMessages)
				standardAdmin.POST("/conversations/:conversation_id/messages",
					middleware.MessageContentLimit("admin"),
					rateLimiter.MessageRateLimit("admin"),
					adminHandler.SendMessage)
				standardAdmin.PATCH("/conversations/:conversation_id", adminHandler.UpdateConversation)
				standardAdmin.POST("/conversations/:conversation_id/accept-handoff", adminHandler.AcceptHandoff)

				standardAdmin.GET("/widget-settings", adminHandler.GetWidgetSettings)
				standardAdmin.PUT("/widget-settings", adminHandler.UpdateWidgetSettings)
				standardAdmin.GET("/ai-provider-settings", adminHandler.GetAIProviderSettings)
				standardAdmin.PUT("/ai-provider-settings", adminHandler.UpdateAIProviderSettings)
				standardAdmin.POST("/ai-provider-settings/test", adminHandler.TestAIProvider)
				standardAdmin.DELETE("/ai-provider-settings/:id", adminHandler.DeleteAIProviderSettings)

				standardAdmin.GET("/stats", adminHandler.GetStats)

				// 知识库：将文档拆分为块用于 RAG 检索
				standardAdmin.GET("/knowledge/documents", knowledgeHandler.ListDocuments)
				standardAdmin.GET("/knowledge/documents/:id", knowledgeHandler.GetDocument)
				standardAdmin.DELETE("/knowledge/documents/:id", knowledgeHandler.DeleteDocument)
				standardAdmin.POST("/knowledge/documents/:id/reindex", knowledgeHandler.ReindexDocument)
				standardAdmin.GET("/knowledge/documents/:id/chunks", knowledgeHandler.ListChunks)
				standardAdmin.GET("/knowledge/search", adminHandler.SearchKnowledge)
			}
		}
	}

	return router
}
