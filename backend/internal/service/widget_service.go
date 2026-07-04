package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/queue"
	"chatio-hub/backend/internal/repository"
)

type WidgetService struct {
	repos *repository.Repository
	queue *queue.AIQueue
}

func NewWidgetService(repos *repository.Repository, aiQueue *queue.AIQueue) *WidgetService {
	return &WidgetService{repos: repos, queue: aiQueue}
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
	return s.repos.CreateConversation(ctx, input.VisitorID, model.ChannelWebWidget, "新会话")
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
	if conversation.VisitorID != input.VisitorID {
		return nil, errors.New("conversation does not belong to visitor")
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

	if !shouldEnqueueAI {
		slog.Info("widget message skipped ai reply - conversation in human control",
			"conversation_id", message.ConversationID,
			"message_id", message.ID,
			"status", conversation.Status,
		)
		return message, nil
	}

	if err := s.queue.EnsureGroup(ctx); err != nil {
		return nil, err
	}
	// AI reply generation is queued after the user message is persisted. The
	// request can return quickly while the worker handles the slow model call.
	err = s.queue.Enqueue(ctx, queue.AIReplyTask{
		TaskID:         repository.NewID(),
		ConversationID: input.ConversationID,
		MessageID:      message.ID,
		RetryCount:     "0",
	})
	if err != nil {
		return nil, err
	}
	slog.Info("widget message queued for ai reply",
		"conversation_id", message.ConversationID,
		"message_id", message.ID,
		"content_length", len([]rune(input.Content)),
	)

	return message, nil
}

func (s *WidgetService) ListMessages(ctx context.Context, conversationID string, afterID string, limit int) ([]model.Message, error) {
	return s.repos.ListMessages(ctx, conversationID, afterID, limit)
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
// whether an AI reply should be enqueued after a visitor sends a message. When
// a human agent is active the conversation stays in human control and the AI is
// skipped; otherwise a new visitor message flips the conversation to pending so
// the worker can pick it up. Extracted so the state machine can be unit-tested
// without a DB.
func computeVisitorMessageTransition(currentStatus string) (targetStatus string, shouldEnqueueAI bool) {
	if currentStatus == model.ConversationStatusHumanActive {
		return currentStatus, false
	}
	return model.ConversationStatusPending, true
}
