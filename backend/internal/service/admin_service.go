package service

import (
	"context"
	"fmt"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

type AdminService struct {
	repos *repository.Repository
}

func NewAdminService(repos *repository.Repository) *AdminService {
	return &AdminService{repos: repos}
}

func (s *AdminService) ListFAQs(ctx context.Context, page int, pageSize int, keyword string, enabled *bool) ([]model.FAQ, int, error) {
	return s.repos.ListFAQs(ctx, page, pageSize, keyword, enabled)
}

func (s *AdminService) CreateFAQ(ctx context.Context, faq model.FAQ) (*model.FAQ, error) {
	return s.repos.CreateFAQ(ctx, faq)
}

func (s *AdminService) UpdateFAQ(ctx context.Context, faq model.FAQ) (*model.FAQ, error) {
	return s.repos.UpdateFAQ(ctx, faq)
}

func (s *AdminService) DeleteFAQ(ctx context.Context, faqID string) error {
	return s.repos.DeleteFAQ(ctx, faqID)
}

func (s *AdminService) ListConversations(ctx context.Context, page int, pageSize int, status string, keyword string) ([]model.Conversation, int, error) {
	return s.repos.ListConversations(ctx, page, pageSize, status, keyword)
}

func (s *AdminService) ListMessages(ctx context.Context, conversationID string) ([]model.Message, error) {
	return s.repos.ListMessages(ctx, conversationID, "", 100)
}

func (s *AdminService) UpdateConversationStatus(ctx context.Context, conversationID string, status string) (*model.Conversation, error) {
	return s.repos.UpdateConversationStatus(ctx, conversationID, status)
}

func (s *AdminService) ListAPILogs(ctx context.Context, page int, pageSize int, conversationID string, status string) ([]model.APILog, int, error) {
	return s.repos.ListAPILogs(ctx, page, pageSize, conversationID, status)
}

func (s *AdminService) GetWidgetSettings(ctx context.Context) (*model.WidgetSettings, error) {
	settings, err := s.repos.GetDefaultWidgetSettings(ctx)
	if err == nil && settings.Appearance != nil {
		normalizeIconType(settings.Appearance)
	}
	return settings, err
}

func (s *AdminService) UpdateWidgetSettings(ctx context.Context, settings model.WidgetSettings) (*model.WidgetSettings, error) {
	if settings.Appearance != nil {
		normalizeIconType(settings.Appearance)
		if err := validateIconContent(settings.Appearance); err != nil {
			return nil, err
		}
	}
	result, err := s.repos.UpdateWidgetSettings(ctx, settings)
	if err == nil && result.Appearance != nil {
		normalizeIconType(result.Appearance)
	}
	return result, err
}

func normalizeIconType(app *model.WidgetAppearance) {
	if app.IconType != "text" {
		app.IconType = "text"
	}
	if app.IconContent == "" {
		app.IconContent = "AI"
	}
}

func validateIconContent(app *model.WidgetAppearance) error {
	if len(app.IconContent) > 4 {
		return fmt.Errorf("icon_content must be 4 characters or less")
	}
	return nil
}

func (s *AdminService) GetAIProviderSettings(ctx context.Context) (*model.AIProviderSettings, error) {
	return s.repos.GetAIProviderSettings(ctx)
}

func (s *AdminService) ListAIProviderSettings(ctx context.Context) ([]model.AIProviderSettings, error) {
	return s.repos.ListAIProviderSettings(ctx)
}

func (s *AdminService) UpdateAIProviderSettings(ctx context.Context, settings model.AIProviderSettings) (*model.AIProviderSettings, error) {
	return s.repos.UpdateAIProviderSettings(ctx, settings)
}

func (s *AdminService) DeleteAIProviderSettings(ctx context.Context, id string) error {
	return s.repos.DeleteAIProviderSettings(ctx, id)
}

func (s *AdminService) CreateAdminMessage(ctx context.Context, conversationID string, content string) (*model.Message, error) {
	if content == "" {
		return nil, fmt.Errorf("content cannot be empty")
	}
	if len(content) > 2000 {
		return nil, fmt.Errorf("content must be 2000 characters or less")
	}

	// Check conversation exists
	conv, err := s.repos.GetConversation(ctx, conversationID)
	if err != nil {
		return nil, fmt.Errorf("conversation not found: %w", err)
	}

	msg := model.Message{
		ConversationID: conversationID,
		SenderType:     model.MessageSenderAdmin,
		Content:        content,
		Status:         model.MessageStatusSent,
	}

	created, err := s.repos.CreateMessage(ctx, msg)
	if err != nil {
		return nil, err
	}

	// Update conversation status to human_active if currently needs_human or open
	if conv.Status == model.ConversationStatusNeedsHuman || conv.Status == model.ConversationStatusOpen || conv.Status == model.ConversationStatusPending {
		_, _ = s.repos.UpdateConversationStatus(ctx, conversationID, model.ConversationStatusHumanActive)
	}

	return created, nil
}
