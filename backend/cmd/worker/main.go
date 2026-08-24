package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/service"
	"chatio-hub/backend/internal/storage"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	postgresPool, err := storage.NewPostgresPool(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer postgresPool.Close()

	repos := repository.New(postgresPool, cfg.EncryptionKey)
	if err := repos.Migrate(ctx); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	redisClient, err := storage.NewRedisClient(ctx, cfg.Redis)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("close redis: %v", err)
		}
	}()

	embedder, err := embedding.NewFromConfig(cfg.Embedding)
	if err != nil {
		log.Fatalf("init embedder: %v", err)
	}

	// 创建 Messaging Client，统一管理 Redis Stream 和 Pub/Sub
	messagingClient := messaging.NewClient(redisClient)

	services := service.NewContainer(service.ContainerConfig{
		Repos:     repos,
		Messaging: messagingClient,
		Embedder:  embedder,
	})

	consumer := os.Getenv("WORKER_CONSUMER")
	if consumer == "" {
		consumer = "worker-1"
	}

	// Worker 进程只消费任务，没有 HTTP 接口
	log.Printf("chatio-hub worker started as %s", consumer)
	if err := services.Worker.Run(ctx, consumer); err != nil && err != context.Canceled {
		log.Fatalf("worker stopped: %v", err)
	}
}
