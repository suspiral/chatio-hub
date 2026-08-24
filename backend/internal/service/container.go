package service

import (
	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/repository"
)

type ContainerConfig struct {
	Repos     *repository.Repository
	Messaging *messaging.Client
	Embedder  embedding.Embedder
}

type Container struct {
	Widget    *WidgetService
	Admin     *AdminService
	Worker    *WorkerService
	Knowledge *KnowledgeService
}

func NewContainer(cfg ContainerConfig) *Container {
	// 初始化支持多个模型供应商的 AI 路由器
	aiRouter := ai.NewRouter()

	// 初始化各项业务服务
	admin := NewAdminService(cfg.Repos, cfg.Messaging, cfg.Embedder)
	knowledge := NewKnowledgeService(cfg.Repos, cfg.Embedder)

	return &Container{
		Widget: NewWidgetService(
			cfg.Repos,
			cfg.Messaging, // taskEnqueuer
			cfg.Messaging, // publisher
		),
		Admin: admin,
		Worker: NewWorkerService(
			cfg.Repos,
			cfg.Messaging, // taskEnqueuer
			cfg.Messaging, // taskConsumer
			cfg.Messaging, // publisher
			aiRouter,
			cfg.Embedder,
		),
		Knowledge: knowledge,
	}
}
