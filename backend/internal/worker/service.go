package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

type Service struct {
	repos        *repository.Repository
	taskEnqueuer replyTaskEnqueuer
	taskConsumer replyTaskConsumer
	publisher    messagePublisher
	agentRunner  agentRunner // Agent 运行器
}

const maxAIReplyRetries = 3

func NewService(
	repos *repository.Repository,
	taskEnqueuer replyTaskEnqueuer,
	taskConsumer replyTaskConsumer,
	publisher messagePublisher,
	runner agentRunner,
) *Service {
	return &Service{
		repos:        repos,
		taskEnqueuer: taskEnqueuer,
		taskConsumer: taskConsumer,
		publisher:    publisher,
		agentRunner:  runner,
	}
}

// Run 启动 Worker 消费循环
func (s *Service) Run(ctx context.Context, consumer string) error {
	return s.taskConsumer.ConsumeAIReplies(ctx, consumer, s.HandleTask)
}

func (s *Service) HandleTask(ctx context.Context, task messaging.AIReplyTask) error {
	start := time.Now()
	retryCount, _ := strconv.Atoi(task.RetryCount)
	slog.Info("ai task started",
		"task_id", task.TaskID,
		"conversation_id", task.ConversationID,
		"message_id", task.MessageID,
		"retry_count", retryCount,
	)

	// 管理员已接管或会话已关闭时提前跳过 AI 处理，避免浪费模型调用
	conv, err := s.repos.GetConversation(ctx, task.ConversationID)
	if err != nil {
		return fmt.Errorf("load conversation %s: %w", task.ConversationID, err)
	}
	if conv.Status == model.ConversationStatusHumanActive || conv.Status == model.ConversationStatusClosed {
		slog.Info("ai task skipped because conversation is not open for ai",
			"task_id", task.TaskID,
			"conversation_id", task.ConversationID,
			"message_id", task.MessageID,
			"status", conv.Status,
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

	// Worker 从 PostgreSQL 重新构建上下文，不直接信任队列数据；
	// Stream 只携带 ID，而且任务可能在较晚时间重试。
	messages, err := s.repos.ListRecentMessages(ctx, task.ConversationID, 20)
	if err != nil {
		return err
	}
	if len(messages) == 0 {
		return fmt.Errorf("no messages found for conversation %s", task.ConversationID)
	}

	// 从历史消息中移除当前消息，避免重复
	// ListRecentMessages 返回包含触发消息的所有最近消息
	recentMessages := make([]model.Message, 0, len(messages))
	for _, msg := range messages {
		if msg.ID != current.ID {
			recentMessages = append(recentMessages, msg)
		}
	}

	// 加载 AI 供应商配置
	settings, err := s.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return err
	}

	// 调用 Agent 生成回复
	// Runtime 不再查询数据库，所有数据由 Worker Service 加载并传入
	stream := newStreamEmitter(s.publisher, task.ConversationID, task.TaskID)
	result, runErr := s.agentRunner.Run(ctx, agent.RunRequest{
		ConversationID:     task.ConversationID,
		CurrentMessage:     *current,
		RecentMessages:     recentMessages,
		AIProviderSettings: *settings,
		StreamObserver:     stream,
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
		// 先发布最后一批增量，再持久化最终消息并发送 completed 事件。
		stream.Finish(ctx)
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
			stream.Fail(ctx)
			slog.Info("ai reply discarded because conversation left ai control",
				"task_id", task.TaskID,
				"conversation_id", task.ConversationID,
				"message_id", task.MessageID,
			)
			return nil
		}
		if createErr != nil {
			stream.Fail(ctx)
			return createErr
		}

		// 尽力发布消息事件，失败不影响回复入库结果
		var publishErr error
		if stream.started {
			publishErr = s.publisher.PublishMessageCompleted(ctx, task.TaskID, assistantMsg)
		} else {
			publishErr = s.publisher.PublishMessage(ctx, assistantMsg)
		}
		if publishErr != nil {
			slog.Warn("发布消息事件失败",
				"conversation_id", task.ConversationID,
				"message_id", assistantMsg.ID,
				"err", publishErr,
			)
		}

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
		stream.Fail(ctx)
		// 鉴权、配置或模型名称错误无法通过重试恢复，
		// 此时继续等待三轮退避只会无意义地推迟降级回复。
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
			// 重新入队前采用带随机抖动的指数退避，为供应商的 429 或 5xx
			// 错误留出恢复时间。随机抖动会打散并发任务，避免所有任务在相同
			// 时间点重试并再次触发限流。这里直接阻塞当前失败任务的处理，
			// 其他 Worker 仍可继续消费队列，代价小于形成重试风暴。
			backoff := time.Duration(1<<retryCount) * time.Second          // 1s, 2s, 4s
			jitter := time.Duration(rand.Intn(601)-300) * time.Millisecond // ±300ms
			select {
			case <-time.After(backoff + jitter):
			case <-ctx.Done():
				return ctx.Err()
			}
			if enqueueErr := s.taskEnqueuer.EnqueueAIReply(ctx, task); enqueueErr != nil {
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

func (s *Service) createFallbackReply(ctx context.Context, messageID string, conversationID string) error {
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

	// 非人工接管且未关闭的会话切换为等待人工
	conv, err := s.repos.GetConversation(ctx, conversationID)
	if err != nil {
		slog.Warn("读取 fallback 会话状态失败", "conversation_id", conversationID, "err", err)
	} else if conv.Status != model.ConversationStatusHumanActive && conv.Status != model.ConversationStatusClosed {
		if _, updateErr := s.repos.UpdateConversationStatus(ctx, conversationID, model.ConversationStatusNeedsHuman); updateErr != nil {
			slog.Warn("更新 fallback 会话状态失败", "conversation_id", conversationID, "err", updateErr)
		}
	}

	// 尽力发布降级回复事件，失败不影响回复入库结果
	if err := s.publisher.PublishMessage(ctx, assistantMsg); err != nil {
		slog.Warn("发布 fallback 消息事件失败",
			"conversation_id", conversationID,
			"message_id", assistantMsg.ID,
			"err", err,
		)
	}

	slog.Info("ai fallback reply created",
		"conversation_id", conversationID,
		"message_id", messageID,
		"assistant_message_id", assistantMsg.ID,
	)
	return nil
}

// isRetryableRunErr 判断失败的 AI 调用是否值得重试。
// 鉴权失败、模型名称错误和不支持的供应商不会因重试而恢复，继续退避只会
// 推迟降级回复。当前运行时会包装供应商错误，因此暂时根据错误字符串判断；
// 后续可由 AI 包提供明确的错误类型来替代。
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

// convertAgentTrace 将 Agent 执行轨迹转换为数据库模型使用的执行轨迹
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
