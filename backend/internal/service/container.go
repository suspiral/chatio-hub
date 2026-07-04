package service

import (
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/repository"
)

type ContainerConfig struct {
	Repos *repository.Repository
	Redis *redis.Client
}

type Container struct {
	Widget *WidgetService
	Admin  *AdminService
	Worker *WorkerService
}

func NewContainer(cfg ContainerConfig) *Container {
	aiQueue := queue.NewAIQueue(cfg.Redis)
	aiRouter := ai.NewRouter()

	// Initialize embedding client if JINA_API_KEY is set
	var embeddingClient *embedding.JinaEmbedding
	if jinaKey := os.Getenv("JINA_API_KEY"); jinaKey != "" {
		dimensions := 768
		if dimStr := os.Getenv("EMBEDDING_DIMENSIONS"); dimStr != "" {
			if dim, err := strconv.Atoi(dimStr); err == nil {
				dimensions = dim
			}
		}
		embeddingClient = embedding.NewJinaEmbedding(jinaKey, dimensions)
	}

	admin := NewAdminService(cfg.Repos, cfg.Redis, embeddingClient)
	return &Container{
		Widget: NewWidgetService(cfg.Repos, aiQueue, cfg.Redis),
		Admin:  admin,
		Worker: NewWorkerService(cfg.Repos, aiQueue, aiRouter, embeddingClient),
	}
}
