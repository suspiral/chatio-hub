package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/repository"
)

type WidgetService struct {
	repos *repository.Repository
	queue *queue.AIQueue
	redis *redis.Client
}

func NewWidgetService(repos *repository.Repository, aiQueue *queue.AIQueue, redis *redis.Client) *WidgetService {
	return &WidgetService{repos: repos, queue: aiQueue, redis: redis}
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
	// Validate ownership: both visitor_id and site_key must match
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

	// Determine target status based on current conversation state
	targetStatus, shouldEnqueueAI := computeVisitorMessageTransition(conversation.Status)

	// client_message_id becomes external_id in storage. This gives the widget a
	// safe retry path if the HTTP request succeeds but the browser misses the response.
	message, err := s.repos.CreateVisitorMessage(ctx, model.Message{
		ConversationID: input.ConversationID,
		Content:        input.Content,
		ExternalID:     externalIDPtr,
	}, targetStatus)
	if err != nil {
		return nil, err
	}

	// Push the visitor's message to the admin console in real time. Without this
	// the agent only sees the visitor's message when the AI reply arrives (or,
	// in human_active mode where no AI reply is generated, never via WS — only
	// via the 3s polling fallback). Publishing here makes both sides symmetric.
	PublishMessagePush(ctx, s.redis, message, nil)

	if !shouldEnqueueAI {
		slog.Info("widget message skipped ai reply - conversation in human control",
			"conversation_id", message.ConversationID,
			"message_id", message.ID,
			"status", conversation.Status,
		)
		return message, nil
	}

	// AI reply generation is queued after the user message is persisted. The
	// request can return quickly while the worker handles the slow model call.
	task := queue.AIReplyTask{
		TaskID:         repository.NewID(),
		ConversationID: input.ConversationID,
		MessageID:      message.ID,
		RetryCount:     "0",
	}
	if err := s.enqueueAIReply(ctx, task); err != nil {
		// The visitor's message is already persisted. Returning an error here
		// would make the browser retry, but CreateVisitorMessage's ON CONFLICT
		// dedup returns the same message id while the AI task still fails to
		// enqueue — the visitor would never get a reply and see a confusing
		// error. Instead: log loudly, flip the conversation to needs_human so a
		// human agent sees it in their queue (the worker's handoff path only
		// triggers when a task IS enqueued and the provider fails, so we can't
		// rely on it here), and return the message so the visitor sees their
		// own message. This avoids silent data loss under persistent Redis trouble.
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

// enqueueAIReply ensures the consumer group exists and enqueues the AI task,
// retrying both on transient Redis hiccups with backoff. It returns the last
// error if all attempts fail; the caller is responsible for the degrade path.
func (s *WidgetService) enqueueAIReply(ctx context.Context, task queue.AIReplyTask) error {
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
		// EnsureGroup is idempotent (BUSYGROUP is swallowed); calling it inside
		// the loop means a transient failure on group-create is retried too,
		// not only XADD. Without this a Redis outage at first message would
		// fail EnsureGroup and bypass the Enqueue retry entirely.
		if err := s.queue.EnsureGroup(ctx); err != nil {
			lastErr = fmt.Errorf("ensure group: %w", err)
			continue
		}
		if err := s.queue.Enqueue(ctx, task); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	return lastErr
}

func (s *WidgetService) ListMessages(ctx context.Context, siteKey, visitorID, conversationID, afterID, beforeID string, limit int) ([]model.Message, bool, error) {
	// Validate site_key ownership
	if err := s.validateSiteKey(ctx, siteKey); err != nil {
		return nil, false, err
	}

	// Validate conversation ownership
	conversation, err := s.repos.GetConversation(ctx, conversationID)
	if err != nil {
		return nil, false, errors.New("conversation not found")
	}

	// Verify the conversation belongs to the visitor and site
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

// computeVisitorMessageTransition decides the conversation's target status and
// whether an AI reply should be enqueued after a visitor sends a message.
//
// State machine rules:
// - human_active: stays human_active, no AI (human agent has control)
// - ai_active or pending: transitions to pending, enqueue AI (visitor needs reply)
// - closed or any other: transitions to pending, enqueue AI (reopen conversation)
//
// This ensures:
// 1. AI replies move conversation to ai_active (done in CreateAssistantReply)
// 2. Visitor messages trigger AI unless human agent is active
// 3. Human agent messages keep control (done in CreateAdminMessage)
func computeVisitorMessageTransition(currentStatus string) (targetStatus string, shouldEnqueueAI bool) {
	if currentStatus == model.ConversationStatusHumanActive {
		return currentStatus, false
	}
	return model.ConversationStatusPending, true
}
