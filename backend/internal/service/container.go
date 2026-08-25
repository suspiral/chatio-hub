package service

import (
	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/agent/tools"
	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/rag"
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

	// 组装 Agent 依赖
	// 1. 创建 RAG 检索器（实现 KnowledgeSearcher）
	ragRetriever := rag.NewRetriever(cfg.Repos, cfg.Embedder)

	// 2. Repository 已实现 HandoffStore（UpdateConversationHandoff + CreateHandoffEvent）
	var handoffStore tools.HandoffStore = cfg.Repos

	// 3. 创建工具工厂
	toolFactory := tools.NewFactory(handoffStore, ragRetriever)

	// 4. 创建 Agent Runtime（不再依赖 Repository）
	agentRuntime := agent.NewRuntime(aiRouter, toolFactory)

	// 5. 创建 WorkerService 并注入 Agent
	worker := NewWorkerService(
		cfg.Repos,
		cfg.Messaging, // taskEnqueuer
		cfg.Messaging, // taskConsumer
		cfg.Messaging, // publisher
		agentRuntime,  // agentRunner
	)

	return &Container{
		Widget: NewWidgetService(
			cfg.Repos,
			cfg.Messaging, // taskEnqueuer
			cfg.Messaging, // publisher
		),
		Admin:     admin,
		Worker:    worker,
		Knowledge: knowledge,
	}
}
