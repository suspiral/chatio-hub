package service

import (
	"context"
	"fmt"
	"strings"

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
	// Migrate legacy icon_type values to "text"
	if app.IconType == "emoji" || app.IconType == "ai-mark" || app.IconType == "built-in" {
		app.IconType = "text"
	}
	// Default to text if empty
	if app.IconType == "" {
		app.IconType = "text"
		if app.IconContent == "" {
			app.IconContent = "AI"
		}
	}
}

func validateIconContent(app *model.WidgetAppearance) error {
	if app.IconType == "text" {
		if len(app.IconContent) > 4 {
			return fmt.Errorf("icon_content for text type must be 4 characters or less")
		}
		return nil
	}

	if app.IconType != "svg" {
		return nil
	}

	svg := strings.TrimSpace(app.IconContent)
	if len(svg) > 20000 {
		return fmt.Errorf("svg content exceeds 20KB limit")
	}
	if svg == "" || !strings.HasPrefix(strings.ToLower(svg), "<svg") || !strings.Contains(strings.ToLower(svg), "</svg>") {
		return fmt.Errorf("invalid svg format: must start with <svg and contain </svg>")
	}

	forbidden := []string{"<script", "<foreignobject", "javascript:", "onload=", "onclick=", "onerror=", "onmouseover=", "onfocus=", "onblur=", "http://", "https://"}
	lowerSVG := strings.ToLower(svg)
	for _, pattern := range forbidden {
		if strings.Contains(lowerSVG, pattern) {
			return fmt.Errorf("svg contains forbidden content: %s", pattern)
		}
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
