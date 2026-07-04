package service

import (
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/repository"
)

type ContainerConfig struct {
	Repos    *repository.Repository
	Redis    *redis.Client
	Embedder embedding.Embedder
}

type Container struct {
	Widget    *WidgetService
	Admin     *AdminService
	Worker    *WorkerService
	Knowledge *KnowledgeService
}

func NewContainer(cfg ContainerConfig) *Container {
	aiQueue := queue.NewAIQueue(cfg.Redis)
	aiRouter := ai.NewRouter()

	admin := NewAdminService(cfg.Repos, cfg.Redis, cfg.Embedder)
	knowledge := NewKnowledgeService(cfg.Repos, cfg.Embedder)
	return &Container{
		Widget:    NewWidgetService(cfg.Repos, aiQueue, cfg.Redis),
		Admin:     admin,
		Worker:    NewWorkerService(cfg.Repos, aiQueue, aiRouter, cfg.Embedder),
		Knowledge: knowledge,
	}
}
