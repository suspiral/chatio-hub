package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"chatio-hub/backend/internal/messaging"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

type WidgetService struct {
	repos        *repository.Repository
	taskEnqueuer replyTaskEnqueuer
	publisher    messagePublisher
}

func NewWidgetService(
	repos *repository.Repository,
	taskEnqueuer replyTaskEnqueuer,
	publisher messagePublisher,
) *WidgetService {
	return &WidgetService{
		repos:        repos,
		taskEnqueuer: taskEnqueuer,
		publisher:    publisher,
	}
}

type CreateConversationInput struct {
	SiteKey   string
	VisitorID string
	PageURL   string
}

type CreateMessageInput struct {
	SiteKey         string
	ConversationID  string
	VisitorID       string
	ClientMessageID string
	Content         string
}

func (s *WidgetService) GetConfig(ctx context.Context, siteKey string) (*model.WidgetSettings, error) {
	var settings *model.WidgetSettings
	var err error
	if strings.TrimSpace(siteKey) == "" {
		settings, err = s.repos.GetDefaultWidgetSettings(ctx)
	} else {
		settings, err = s.repos.GetWidgetSettings(ctx, siteKey)
	}
	if err == nil && settings != nil && settings.Appearance != nil {
		normalizeIconTypeForRead(settings.Appearance)
	}
	return settings, err
}

func normalizeIconTypeForRead(app *model.WidgetAppearance) {
	if app.IconType == "" {
		app.IconType = "text"
	}
	if app.IconType != "text" && app.IconType != "preset" {
		app.IconType = "text"
	}
	if app.IconContent == "" {
		if app.IconType == "preset" {
			app.IconContent = "chat"
		} else {
			app.IconContent = "AI"
		}
	}
}

func (s *WidgetService) CreateConversation(ctx context.Context, input CreateConversationInput) (*model.Conversation, error) {
	if err := s.validateSiteKey(ctx, input.SiteKey); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.VisitorID) == "" {
		input.VisitorID = repository.NewID()
	}
	return s.repos.CreateConversation(ctx, input.SiteKey, input.VisitorID, model.ChannelWebWidget, "新会话")
}

func (s *WidgetService) CreateMessage(ctx context.Context, input CreateMessageInput) (*model.Message, error) {
	if strings.TrimSpace(input.ConversationID) == "" {
		return nil, errors.New("conversation_id is required")
	}
	if strings.TrimSpace(input.Content) == "" {
		return nil, errors.New("content is required")
	}
	if strings.TrimSpace(input.VisitorID) == "" {
		return nil, errors.New("visitor_id is required")
	}
	if err := s.validateSiteKey(ctx, input.SiteKey); err != nil {
		return nil, err
	}
	conversation, err := s.repos.GetConversation(ctx, input.ConversationID)
	if err != nil {
		return nil, errors.New("conversation not found")
	}
	// 同时校验访客 ID 和站点密钥，确保会话归属正确
	if conversation.VisitorID != input.VisitorID {
		return nil, errors.New("conversation does not belong to visitor")
	}
	if conversation.SiteKey != input.SiteKey {
		return nil, errors.New("conversation does not belong to site")
	}
	if conversation.Status == model.ConversationStatusClosed {
		return nil, errors.New("conversation is closed")
	}

	externalID := input.ClientMessageID
	var externalIDPtr *string
	if strings.TrimSpace(externalID) != "" {
		externalIDPtr = &externalID
	}

	// 根据当前会话状态确定目标状态和是否需要生成 AI 回复
	targetStatus, shouldEnqueueAI := computeVisitorMessageTransition(conversation.Status)

	// 将客户端消息 ID 保存为外部 ID。当请求已成功但浏览器未收到响应时，
	// Widget 可以安全重试，数据库会通过该 ID 去重。
	message, err := s.repos.CreateVisitorMessage(ctx, model.Message{
		ConversationID: input.ConversationID,
		Content:        input.Content,
		ExternalID:     externalIDPtr,
	}, targetStatus)
	if err != nil {
		return nil, err
	}

	// 实时向管理端推送访客消息。否则管理端只能等 AI 回复到达后看到消息；
	// 在人工接管且不生成 AI 回复时，甚至只能依赖三秒轮询。
	// 在消息入库后立即发布，可以让访客端和管理端的实时行为保持一致。
	if err := s.publisher.PublishMessage(ctx, message); err != nil {
		slog.Warn("发布访客消息事件失败",
			"conversation_id", message.ConversationID,
			"message_id", message.ID,
			"err", err,
		)
	}

	if !shouldEnqueueAI {
		slog.Info("widget message skipped ai reply - conversation in human control",
			"conversation_id", message.ConversationID,
			"message_id", message.ID,
			"status", conversation.Status,
		)
		return message, nil
	}

	// 访客消息入库后再提交 AI 回复任务，使接口可以快速返回，
	// 耗时的模型调用由 Worker 异步处理。
	task := messaging.AIReplyTask{
		TaskID:         repository.NewID(),
		ConversationID: input.ConversationID,
		MessageID:      message.ID,
		RetryCount:     "0",
	}
	if err := s.enqueueAIReply(ctx, task); err != nil {
		// 此时访客消息已经入库，直接返回错误会触发浏览器重试；数据库虽然会
		// 根据外部 ID 返回同一条消息，但 AI 任务仍未成功提交，访客最终得不到回复。
		// 因此记录错误并把会话切换为等待人工，让客服能够看到并处理该会话，
		// 同时正常返回已保存的访客消息，避免 Redis 持续故障时静默丢失处理机会。
		slog.Error("widget ai task enqueue failed after retries; marking conversation needs_human",
			"conversation_id", message.ConversationID,
			"message_id", message.ID,
			"err", err,
		)
		if _, ferr := s.repos.UpdateConversationStatus(ctx, message.ConversationID, model.ConversationStatusNeedsHuman); ferr != nil {
			slog.Error("mark conversation needs_human failed",
				"conversation_id", message.ConversationID,
				"err", ferr,
			)
		}
		return message, nil
	}
	slog.Info("widget message queued for ai reply",
		"conversation_id", message.ConversationID,
		"message_id", message.ID,
		"content_length", len([]rune(input.Content)),
	)

	return message, nil
}

// enqueueAIReply 提交 AI 任务，带重试机制
// 如果所有尝试都失败，返回最后一个错误，调用方负责降级处理
func (s *WidgetService) enqueueAIReply(ctx context.Context, task messaging.AIReplyTask) error {
	const maxAttempts = 3
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			delay := time.Duration(1<<(attempt-1)) * 500 * time.Millisecond // 500ms, 1s
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		if err := s.taskEnqueuer.EnqueueAIReply(ctx, task); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	return lastErr
}

func (s *WidgetService) ListMessages(ctx context.Context, siteKey, visitorID, conversationID, afterID, beforeID string, limit int) ([]model.Message, bool, error) {
	// 校验站点密钥
	if err := s.validateSiteKey(ctx, siteKey); err != nil {
		return nil, false, err
	}

	// 查询并校验会话归属
	conversation, err := s.repos.GetConversation(ctx, conversationID)
	if err != nil {
		return nil, false, errors.New("conversation not found")
	}

	// 确认会话同时属于当前访客和站点
	if conversation.VisitorID != visitorID {
		return nil, false, errors.New("conversation does not belong to visitor")
	}
	if conversation.SiteKey != siteKey {
		return nil, false, errors.New("conversation does not belong to site")
	}

	return s.repos.ListMessagesPage(ctx, conversationID, afterID, beforeID, limit)
}

func (s *WidgetService) validateSiteKey(ctx context.Context, siteKey string) error {
	if strings.TrimSpace(siteKey) == "" {
		return errors.New("site_key is required")
	}
	if _, err := s.repos.GetWidgetSettings(ctx, siteKey); err != nil {
		return errors.New("site_key is invalid")
	}
	return nil
}

// computeVisitorMessageTransition 决定访客发送消息后的会话状态，
// 以及是否需要提交 AI 回复任务。
//
// 状态转换规则：
// - human_active：保持人工接管，不提交 AI 任务
// - ai_active 或 pending：切换为 pending 并提交 AI 任务
// - closed 或其他状态：重新打开为 pending 并提交 AI 任务
//
// 由此保证：
// 1. AI 回复生成后，会话由 CreateAssistantReply 切换为 ai_active
// 2. 除人工接管外，访客消息都会触发 AI
// 3. 管理员发送消息后继续保持人工控制
func computeVisitorMessageTransition(currentStatus string) (targetStatus string, shouldEnqueueAI bool) {
	if currentStatus == model.ConversationStatusHumanActive {
		return currentStatus, false
	}
	return model.ConversationStatusPending, true
}
