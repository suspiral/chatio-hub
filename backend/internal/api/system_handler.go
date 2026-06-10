package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/config"
)

type SystemHandlerConfig struct {
	App      config.AppConfig
	Postgres *pgxpool.Pool
	Redis    *redis.Client
}

type SystemHandler struct {
	app      config.AppConfig
	postgres *pgxpool.Pool
	redis    *redis.Client
}

func NewSystemHandler(cfg SystemHandlerConfig) *SystemHandler {
	return &SystemHandler{
		app:      cfg.App,
		postgres: cfg.Postgres,
		redis:    cfg.Redis,
	}
}

func (h *SystemHandler) Health(c *gin.Context) {
	respondOK(c, gin.H{
		"status":      "ok",
		"service":     "chatio-hub-backend",
		"environment": h.app.Environment,
		"version":     h.app.Version,
	})
}

func (h *SystemHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.app.ReadinessTimeout)
	defer cancel()

	checks := gin.H{}
	ready := true

	if err := h.postgres.Ping(ctx); err != nil {
		ready = false
		checks["postgres"] = gin.H{"status": "down", "error": err.Error()}
	} else {
		checks["postgres"] = gin.H{"status": "ok"}
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		ready = false
		checks["redis"] = gin.H{"status": "down", "error": err.Error()}
	} else {
		checks["redis"] = gin.H{"status": "ok"}
	}

	status := http.StatusOK
	state := "ready"
	if !ready {
		status = http.StatusServiceUnavailable
		state = "not_ready"
	}

	c.JSON(status, responseBody{
		Success: ready,
		Data: gin.H{
			"status":      state,
			"service":     "chatio-hub-backend",
			"environment": h.app.Environment,
			"version":     h.app.Version,
			"checked_at":  time.Now().UTC(),
			"checks":      checks,
		},
		RequestID: requestIDFromContext(c),
	})
}
