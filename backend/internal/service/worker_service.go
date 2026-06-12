package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/repository"
)

type WorkerService struct {
	repos *repository.Repository
	queue *queue.AIQueue
	ai    ai.Provider
	redis *redis.Client
}

const maxAIReplyRetries = 3

func NewWorkerService(repos *repository.Repository, aiQueue *queue.AIQueue, aiProvider ai.Provider) *WorkerService {
	return &WorkerService{repos: repos, queue: aiQueue, ai: aiProvider}
}

func (s *WorkerService) SetRedis(redis *redis.Client) {
	s.redis = redis
}

func (s *WorkerService) Run(ctx context.Context, redisClient *redis.Client, consumer string) error {
	if err := s.queue.EnsureGroup(ctx); err != nil {
		return err
	}
	slog.Info("ai worker queue ready",
		"stream", queue.AIReplyStream,
		"group", queue.AIWorkerGroup,
		"consumer", consumer,
	)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		streams, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    queue.AIWorkerGroup,
			Consumer: consumer,
			Streams:  []string{queue.AIReplyStream, ">"},
			Count:    1,
			// Blocking keeps the loop idle without busy polling when there is no work.
			Block: 5 * time.Second,
		}).Result()
		if err != nil {
			if err == redis.Nil {
				continue
			}
			if err.Error() == "NOGROUP No such key 'ai.reply.requested' or consumer group 'ai-workers' in XREADGROUP with GROUP option" {
				if initErr := s.queue.EnsureGroup(ctx); initErr != nil {
					slog.Error("recreate ai queue group failed",
						"stream", queue.AIReplyStream,
						"group", queue.AIWorkerGroup,
						"err", initErr,
					)
				}
				continue
			}
			slog.Error("read ai queue failed",
				"stream", queue.AIReplyStream,
				"group", queue.AIWorkerGroup,
				"consumer", consumer,
				"err", err,
			)
			continue
		}

		for _, stream := range streams {
			for _, message := range stream.Messages {
				task := queue.TaskFromMessage(message)
				slog.Info("ai task received",
					"stream_id", message.ID,
					"task_id", task.TaskID,
					"conversation_id", task.ConversationID,
					"message_id", task.MessageID,
					"retry_count", task.RetryCount,
					"consumer", consumer,
				)
				if err := s.HandleTask(ctx, task); err != nil {
					slog.Error("handle ai task failed",
						"task_id", task.TaskID,
						"conversation_id", task.ConversationID,
						"message_id", task.MessageID,
						"retry_count", task.RetryCount,
						"err", err,
					)
					continue
				}
				if err := redisClient.XAck(ctx, queue.AIReplyStream, queue.AIWorkerGroup, message.ID).Err(); err != nil {
					slog.Error("ack ai task failed",
						"stream_id", message.ID,
						"task_id", task.TaskID,
						"err", err,
					)
				}
			}
		}
	}
}

func (s *WorkerService) HandleTask(ctx context.Context, task queue.AIReplyTask) error {
	start := time.Now()
	retryCount, _ := strconv.Atoi(task.RetryCount)
	slog.Info("ai task started",
		"task_id", task.TaskID,
		"conversation_id", task.ConversationID,
		"message_id", task.MessageID,
		"retry_count", retryCount,
	)

	exists, err := s.repos.AssistantReplyExists(ctx, task.MessageID)
	if err != nil {
		return err
	}
	if exists {
		slog.Info("ai task skipped because assistant reply already exists",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
		)
		return nil
	}

	current, err := s.repos.GetMessage(ctx, task.MessageID)
	if err != nil {
		return fmt.Errorf("load task message %s: %w", task.MessageID, err)
	}

	// The worker rebuilds context from PostgreSQL instead of trusting the queue
	// payload, because the stream only carries IDs and may be retried later.
	messages, err := s.repos.ListRecentMessages(ctx, task.ConversationID, 20)
	if err != nil {
		return err
	}
	if len(messages) == 0 {
		return fmt.Errorf("no messages found for conversation %s", task.ConversationID)
	}

	faqs, err := s.repos.SearchFAQs(ctx, current.Content, 3)
	if err != nil {
		return err
	}

	settings, err := s.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return err
	}
	slog.Info("ai provider settings loaded",
		"task_id", task.TaskID,
		"provider", settings.ProviderType,
		"model", settings.Model,
		"base_url", settings.BaseURL,
		"enabled", settings.Enabled,
		"has_api_key", settings.APIKey != "",
		"timeout_seconds", settings.TimeoutSeconds,
		"history_messages", len(messages),
		"faq_matches", len(faqs),
	)
	if !settings.Enabled {
		return fmt.Errorf("ai provider is disabled")
	}

	history := make([]ai.Message, 0, len(messages))
	for _, msg := range messages {
		if msg.ID == current.ID || msg.CreatedAt.After(current.CreatedAt) {
			continue
		}
		role := "user"
		if msg.SenderType == model.MessageSenderAssistant {
			role = "assistant"
		}
		history = append(history, ai.Message{Role: role, Content: msg.Content})
	}

	resp, err := s.ai.GenerateReply(ctx, ai.GenerateReplyRequest{
		ProviderSettings: *settings,
		SystemPrompt:     "你是网站客服助手。回答要简洁、准确、礼貌；如果知识库没有答案，不要编造。",
		FAQContext:       faqs,
		History:          history,
		CurrentMessage:   current.Content,
	})

	var status = "success"
	var errorCode *string
	var errorMessage *string
	var latencyMS int
	var inputTokens int
	var outputTokens int
	provider := settings.ProviderType
	modelName := settings.Model
	if err != nil {
		status = "failed"
		code := "AI_PROVIDER_ERROR"
		message := err.Error()
		errorCode = &code
		errorMessage = &message
		slog.Warn("ai reply generation failed",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
			"provider", settings.ProviderType,
			"model", settings.Model,
			"retry_count", retryCount,
			"err", err,
		)
	} else {
		provider = resp.Provider
		modelName = resp.Model
		latencyMS = resp.LatencyMS
		inputTokens = resp.InputTokens
		outputTokens = resp.OutputTokens
		replyTo := current.ID
		assistantMsg, createErr := s.repos.CreateMessage(ctx, model.Message{
			ConversationID:   task.ConversationID,
			SenderType:       model.MessageSenderAssistant,
			Content:          resp.Content,
			Status:           model.MessageStatusSent,
			ReplyToMessageID: &replyTo,
		})
		if createErr != nil {
			return createErr
		}
		s.publishMessagePush(ctx, assistantMsg)
		slog.Info("ai reply generated",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
			"assistant_message_id", assistantMsg.ID,
			"provider", provider,
			"model", modelName,
			"latency_ms", latencyMS,
			"input_tokens", inputTokens,
			"output_tokens", outputTokens,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}

	messageID := task.MessageID
	conversationID := task.ConversationID
	if _, logErr := s.repos.CreateAPILog(ctx, model.APILog{
		ConversationID: &conversationID,
		MessageID:      &messageID,
		Provider:       provider,
		Model:          modelName,
		Status:         status,
		LatencyMS:      latencyMS,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		ErrorCode:      errorCode,
		ErrorMessage:   errorMessage,
	}); logErr != nil {
		slog.Error("create ai api log failed",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
			"provider", provider,
			"model", modelName,
			"status", status,
			"err", logErr,
		)
		return logErr
	}

	if err != nil {
		if retryCount < maxAIReplyRetries {
			task.RetryCount = strconv.Itoa(retryCount + 1)
			// Re-enqueue a new task rather than sleeping inside the consumer loop.
			if enqueueErr := s.queue.Enqueue(ctx, task); enqueueErr != nil {
				slog.Error("ai retry enqueue failed",
					"task_id", task.TaskID,
					"conversation_id", task.ConversationID,
					"message_id", task.MessageID,
					"next_retry_count", task.RetryCount,
					"err", enqueueErr,
				)
				return enqueueErr
			}
			slog.Warn("ai task retry scheduled",
				"task_id", task.TaskID,
				"conversation_id", task.ConversationID,
				"message_id", task.MessageID,
				"next_retry_count", task.RetryCount,
				"max_retries", maxAIReplyRetries,
			)
			return nil
		}
		slog.Error("ai task exhausted retries; creating fallback reply",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
			"retry_count", retryCount,
			"max_retries", maxAIReplyRetries,
			"err", err,
		)
		return s.createFallbackReply(ctx, task.MessageID, task.ConversationID)
	}

	return nil
}

func (s *WorkerService) createFallbackReply(ctx context.Context, messageID string, conversationID string) error {
	replyTo := messageID
	assistantMsg, err := s.repos.CreateMessage(ctx, model.Message{
		ConversationID:   conversationID,
		SenderType:       model.MessageSenderAssistant,
		Content:          "抱歉，我暂时无法生成回复。你可以稍后再试，或联系人工支持继续处理。",
		Status:           model.MessageStatusFailed,
		ReplyToMessageID: &replyTo,
	})
	if err != nil {
		slog.Error("create ai fallback reply failed",
			"conversation_id", conversationID,
			"message_id", messageID,
			"err", err,
		)
		return err
	}

	// Mark conversation as needs_human if not already in human_active or closed
	conv, err := s.repos.GetConversation(ctx, conversationID)
	if err == nil {
		if conv.Status != model.ConversationStatusHumanActive && conv.Status != model.ConversationStatusClosed {
			_, _ = s.repos.UpdateConversationStatus(ctx, conversationID, model.ConversationStatusNeedsHuman)
		}
	}

	slog.Info("ai fallback reply created",
		"conversation_id", conversationID,
		"message_id", messageID,
		"assistant_message_id", assistantMsg.ID,
	)
	return nil
}

func (s *WorkerService) publishMessagePush(ctx context.Context, msg *model.Message) {
	if s.redis == nil {
		return
	}

	event := map[string]any{
		"conversation_id": msg.ConversationID,
		"message_id":      msg.ID,
		"content":         msg.Content,
		"sender_type":     msg.SenderType,
		"created_at":      msg.CreatedAt.Format(time.RFC3339),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		slog.Error("marshal message push event failed",
			"conversation_id", msg.ConversationID,
			"message_id", msg.ID,
			"err", err,
		)
		return
	}

	if err := s.redis.Publish(ctx, "chatio.message.push", payload).Err(); err != nil {
		slog.Error("publish message push failed",
			"conversation_id", msg.ConversationID,
			"message_id", msg.ID,
			"err", err,
		)
	}
}
