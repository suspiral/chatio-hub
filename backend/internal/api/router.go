package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/middleware"
)

type RouterConfig struct {
	App      config.AppConfig
	CORS     config.CORSConfig
	Postgres *pgxpool.Pool
	Redis    *redis.Client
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

	apiGroup := router.Group("/api")
	{
		system := apiGroup.Group("/system")
		{
			system.GET("/health", systemHandler.Health)
			system.GET("/ready", systemHandler.Ready)
		}
	}

	return router
}
