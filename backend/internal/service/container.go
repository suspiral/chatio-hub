package service

import (
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/ai"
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
	// Keep service wiring here so API handlers and the worker share the same business layer.
	aiQueue := queue.NewAIQueue(cfg.Redis)
	aiRouter := ai.NewRouter()
	admin := NewAdminService(cfg.Repos, cfg.Redis)
	return &Container{
		Widget: NewWidgetService(cfg.Repos, aiQueue),
		Admin:  admin,
		Worker: NewWorkerService(cfg.Repos, aiQueue, aiRouter),
	}
}
