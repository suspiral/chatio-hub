package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/repository"
)

type WorkerService struct {
	repos   *repository.Repository
	queue   *queue.AIQueue
	ai      ai.Provider
	redis   *redis.Client
	runtime *agent.Runtime
}

const maxAIReplyRetries = 3

func NewWorkerService(repos *repository.Repository, aiQueue *queue.AIQueue, aiProvider ai.Provider, embeddingClient embedding.Embedder) *WorkerService {
	return &WorkerService{
		repos:   repos,
		queue:   aiQueue,
		ai:      aiProvider,
		runtime: agent.NewRuntime(repos, aiProvider, embeddingClient),
	}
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

	// pendingMinIdle: visibility timeout for stuck tasks. Tasks remain in pending
	// state for this duration before being auto-claimed by another consumer.
	// Should be longer than the slowest expected AI model call (including network,
	// RAG retrieval, and multi-step reasoning) to avoid premature task stealing.
	const pendingMinIdle = 120 * time.Second

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Drain any stuck pending tasks first. XAutoClaim returns instantly when
		// there is nothing to reclaim, so this is cheap between blocking reads.
		s.recoverPendingMessages(ctx, redisClient, consumer, pendingMinIdle)

		streams, err := redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    queue.AIWorkerGroup,
			Consumer: consumer,
			Streams:  []string{queue.AIReplyStream, ">"},
			Count:    1,
			// Shorter than the pending recovery interval so we wake up to reclaim
			// stuck tasks even when no new messages arrive. Blocking keeps the
			// loop idle without busy polling.
			Block: 2 * time.Second,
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

// recoverPendingMessages re-delivers stuck pending tasks to this consumer and
// re-runs them. It loops until XAutoClaim returns nothing, draining a backlog
// in one pass. A failure during handling leaves the message pending (not ACKed)
// so it will be retried again on the next recovery pass after minIdle.
func (s *WorkerService) recoverPendingMessages(ctx context.Context, redisClient *redis.Client, consumer string, minIdle time.Duration) {
	for {
		claimed, err := s.queue.ClaimPending(ctx, consumer, minIdle, 10)
		if err != nil {
			slog.Warn("claim pending ai tasks failed", "consumer", consumer, "err", err)
			return
		}
		if len(claimed) == 0 {
			return
		}
		for _, message := range claimed {
			task := queue.TaskFromMessage(message)
			slog.Info("reclaiming stuck ai task",
				"stream_id", message.ID,
				"task_id", task.TaskID,
				"conversation_id", task.ConversationID,
				"message_id", task.MessageID,
				"retry_count", task.RetryCount,
				"consumer", consumer,
			)
			if err := s.HandleTask(ctx, task); err != nil {
				slog.Error("handle reclaimed ai task failed",
					"task_id", task.TaskID,
					"conversation_id", task.ConversationID,
					"message_id", task.MessageID,
					"err", err,
				)
				// Leave un-ACKed; it stays pending and will be retried on the
				// next recovery pass.
				continue
			}
			if err := redisClient.XAck(ctx, queue.AIReplyStream, queue.AIWorkerGroup, message.ID).Err(); err != nil {
				slog.Error("ack reclaimed ai task failed",
					"stream_id", message.ID,
					"task_id", task.TaskID,
					"err", err,
				)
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

	// Check conversation status: skip if admin has taken over (human_active)
	conv, err := s.repos.GetConversation(ctx, task.ConversationID)
	if err != nil {
		return fmt.Errorf("load conversation %s: %w", task.ConversationID, err)
	}
	if conv.Status == model.ConversationStatusHumanActive {
		slog.Info("ai task skipped because conversation is in human_active state",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
		)
		return nil
	}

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

	settings, err := s.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return err
	}

	result, runErr := s.runtime.Run(ctx, agent.RunRequest{
		ConversationID: task.ConversationID,
		MessageID:      task.MessageID,
		VisitorMessage: current.Content,
	})

	var latencyMS int
	var inputTokens int
	var outputTokens int
	provider := settings.ProviderType
	modelName := settings.Model
	if runErr != nil {
		slog.Warn("ai reply generation failed",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
			"provider", settings.ProviderType,
			"model", settings.Model,
			"retry_count", retryCount,
			"err", runErr,
		)
	} else {
		provider = settings.ProviderType
		modelName = settings.Model
		latencyMS = result.LatencyMS
		inputTokens = result.InputTokens
		outputTokens = result.OutputTokens
		replyTo := current.ID
		assistantMsg, createErr := s.repos.CreateAssistantReply(ctx, model.Message{
			ConversationID:   task.ConversationID,
			SenderType:       model.MessageSenderAssistant,
			Content:          result.Reply,
			Status:           model.MessageStatusSent,
			ReplyToMessageID: &replyTo,
			ReasoningTrace:   convertAgentTrace(result.ReasoningTrace),
		})
		if errors.Is(createErr, repository.ErrConversationNotAIControlled) {
			slog.Info("ai reply discarded because conversation left ai control",
				"task_id", task.TaskID,
				"conversation_id", task.ConversationID,
				"message_id", task.MessageID,
			)
			return nil
		}
		if createErr != nil {
			return createErr
		}
		PublishMessagePush(ctx, s.redis, assistantMsg, result.ReasoningTrace)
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

	if runErr != nil {
		// Permanent errors (auth/config/model-name) won't be fixed by retrying;
		// sleeping through 3 backoffs only delays the fallback reply for nothing.
		if !isRetryableRunErr(runErr) {
			slog.Warn("ai task non-retryable error; creating fallback reply",
				"task_id", task.TaskID,
				"conversation_id", task.ConversationID,
				"message_id", task.MessageID,
				"err", runErr,
			)
			return s.createFallbackReply(ctx, task.MessageID, task.ConversationID)
		}
		if retryCount < maxAIReplyRetries {
			task.RetryCount = strconv.Itoa(retryCount + 1)
			// Exponential backoff with jitter before re-enqueueing so a 429/5xx
			// from the provider gets breathing room. Jitter (±300ms) spreads
			// concurrent retries apart — without it every retry-0 task lands at
			// t+1s, retry-1 at t+3s, etc., producing synchronized spikes that
			// re-trigger the very rate limit we're backing off from. We block
			// here (not time.AfterFunc) because the worker is already in an error
			// path; a few seconds of stall is preferable to a retry storm, and
			// other workers keep draining the stream.
			backoff := time.Duration(1<<retryCount) * time.Second          // 1s, 2s, 4s
			jitter := time.Duration(rand.Intn(601)-300) * time.Millisecond // ±300ms
			select {
			case <-time.After(backoff + jitter):
			case <-ctx.Done():
				return ctx.Err()
			}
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
			"err", runErr,
		)
		return s.createFallbackReply(ctx, task.MessageID, task.ConversationID)
	}

	return nil
}

func (s *WorkerService) createFallbackReply(ctx context.Context, messageID string, conversationID string) error {
	replyTo := messageID
	assistantMsg, err := s.repos.CreateAssistantReply(ctx, model.Message{
		ConversationID:   conversationID,
		SenderType:       model.MessageSenderAssistant,
		Content:          "抱歉，我暂时无法生成回复。你可以稍后再试，或联系人工支持继续处理。",
		Status:           model.MessageStatusFailed,
		ReplyToMessageID: &replyTo,
	})
	if errors.Is(err, repository.ErrConversationNotAIControlled) {
		slog.Info("ai fallback discarded because conversation left ai control",
			"conversation_id", conversationID,
			"message_id", messageID,
		)
		return nil
	}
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

// isRetryableRunErr decides whether a failed AI run is worth retrying. Permanent
// errors (bad auth, bad model name, unsupported provider) won't be fixed by a
// retry — sleeping through the backoff only delays the fallback reply. This is
// a heuristic on the error string because the runtime wraps the provider error;
// a future refactor could expose a typed error from the ai package instead.
func isRetryableRunErr(err error) bool {
	if err == nil {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, marker := range []string{
		"401", "403", "unauthorized", "forbidden",
		"api_key", "api key", "invalid_api_key",
		"unsupported", "not found", "model_not_found",
	} {
		if strings.Contains(msg, marker) {
			return false
		}
	}
	return true
}

// convertAgentTrace converts agent.ReasoningTrace to model.ReasoningTrace
func convertAgentTrace(agentTrace *agent.ReasoningTrace) *model.ReasoningTrace {
	if agentTrace == nil {
		return nil
	}

	modelTrace := &model.ReasoningTrace{
		TotalTime: agentTrace.TotalTime,
		Steps:     make([]model.ReasoningStep, len(agentTrace.Steps)),
	}

	for i, step := range agentTrace.Steps {
		modelTrace.Steps[i] = model.ReasoningStep{
			Type:      step.Type,
			Timestamp: step.Timestamp,
			Title:     step.Title,
			Content:   step.Content,
			Data:      step.Data,
			Duration:  step.Duration,
		}
	}

	if agentTrace.TokenUsage != nil {
		modelTrace.TokenUsage = &model.TokenUsage{
			PromptTokens:     agentTrace.TokenUsage.PromptTokens,
			CompletionTokens: agentTrace.TokenUsage.CompletionTokens,
			TotalTokens:      agentTrace.TokenUsage.TotalTokens,
		}
	}

	return modelTrace
}
