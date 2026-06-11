package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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
					log.Printf("recreate ai queue group: %v", initErr)
				}
				continue
			}
			log.Printf("read ai queue: %v", err)
			continue
		}

		for _, stream := range streams {
			for _, message := range stream.Messages {
				task := queue.TaskFromMessage(message)
				if err := s.HandleTask(ctx, task); err != nil {
					log.Printf("handle ai task %s: %v", task.TaskID, err)
					continue
				}
				if err := redisClient.XAck(ctx, queue.AIReplyStream, queue.AIWorkerGroup, message.ID).Err(); err != nil {
					log.Printf("ack ai task %s: %v", task.TaskID, err)
				}
			}
		}
	}
}

func (s *WorkerService) HandleTask(ctx context.Context, task queue.AIReplyTask) error {
	exists, err := s.repos.AssistantReplyExists(ctx, task.MessageID)
	if err != nil {
		return err
	}
	if exists {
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
		return logErr
	}

	if err != nil {
		retryCount, _ := strconv.Atoi(task.RetryCount)
		if retryCount < maxAIReplyRetries {
			task.RetryCount = strconv.Itoa(retryCount + 1)
			// Re-enqueue a new task rather than sleeping inside the consumer loop.
			return s.queue.Enqueue(ctx, task)
		}
		return s.createFallbackReply(ctx, task.MessageID, task.ConversationID)
	}

	return nil
}

func (s *WorkerService) createFallbackReply(ctx context.Context, messageID string, conversationID string) error {
	replyTo := messageID
	_, err := s.repos.CreateMessage(ctx, model.Message{
		ConversationID:   conversationID,
		SenderType:       model.MessageSenderAssistant,
		Content:          "抱歉，我暂时无法生成回复。你可以稍后再试，或联系人工支持继续处理。",
		Status:           model.MessageStatusFailed,
		ReplyToMessageID: &replyTo,
	})
	if err != nil {
		return err
	}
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
		log.Printf("marshal message push event: %v", err)
		return
	}

	if err := s.redis.Publish(ctx, "chatio.message.push", payload).Err(); err != nil {
		log.Printf("publish message push: %v", err)
	}
}

