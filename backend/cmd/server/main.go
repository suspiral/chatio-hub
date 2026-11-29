package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chatio-hub/backend/internal/api"
	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/realtime"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/service"
	"chatio-hub/backend/internal/storage"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "run a local healthcheck request")
	flag.Parse()

	if *healthcheck {
		// Docker 使用同一个二进制文件进行健康检查，避免需要第二个辅助镜像
		runHealthcheck()
		return
	}

	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()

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

	// Server 进程只组装 HTTP 接口需要的业务服务
	widgetService := service.NewWidgetService(repos, messagingClient, messagingClient)
	adminService := service.NewAdminService(repos, messagingClient, embedder)
	knowledgeService := service.NewKnowledgeService(repos, embedder)

	// 初始化 SSE Broker，用于实时消息流
	sseBroker := realtime.NewBroker(messagingClient)
	defer sseBroker.Close()

	// HTTP 服务器处理公开和管理 API；后台 AI 任务由 Worker 进程处理
	router := api.NewRouter(api.RouterConfig{
		App:              cfg.App,
		CORS:             cfg.CORS,
		AdminToken:       cfg.AdminToken,
		Postgres:         postgresPool,
		Redis:            redisClient,
		Repository:       repos,
		WidgetService:    widgetService,
		AdminService:     adminService,
		KnowledgeService: knowledgeService,
		SSEBroker:        sseBroker,
	})

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("chatio-hub backend listening on :%s", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdownCtx.Done()

	timeoutCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	log.Println("shutting down backend")
	// 先关闭 SSE Broker 释放长连接，避免 server.Shutdown 卡满超时
	sseBroker.Close()
	if err := server.Shutdown(timeoutCtx); err != nil {
		log.Fatalf("shutdown backend: %v", err)
	}
}

func runHealthcheck() {
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%s/api/system/health", port))
	if err != nil {
		log.Fatalf("healthcheck request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("healthcheck failed with status %d", resp.StatusCode)
	}
}
