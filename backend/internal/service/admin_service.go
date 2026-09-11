package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/rag"
	"chatio-hub/backend/internal/repository"
)

type AdminService struct {
	repos           *repository.Repository
	publisher       messagePublisher
	embeddingClient embedding.Embedder
	retriever       *rag.Retriever
}

func NewAdminService(
	repos *repository.Repository,
	publisher messagePublisher,
	embeddingClient embedding.Embedder,
) *AdminService {
	return &AdminService{
		repos:           repos,
		publisher:       publisher,
		embeddingClient: embeddingClient,
		retriever:       rag.NewRetriever(repos, embeddingClient),
	}
}

func (s *AdminService) ListConversations(ctx context.Context, page int, pageSize int, status string, keyword string) ([]model.Conversation, int, error) {
	return s.repos.ListConversations(ctx, page, pageSize, status, keyword)
}

func (s *AdminService) ListMessages(ctx context.Context, conversationID, beforeID string, limit int) ([]model.Message, bool, error) {
	return s.repos.ListMessagesPage(ctx, conversationID, "", beforeID, limit)
}

func (s *AdminService) UpdateConversationStatus(ctx context.Context, conversationID string, status string) (*model.Conversation, error) {
	if !isValidConversationStatus(status) {
		return nil, fmt.Errorf("invalid status: %s", status)
	}
	conv, err := s.repos.UpdateConversationStatus(ctx, conversationID, status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("conversation not found")
		}
		return nil, err
	}
	return conv, nil
}

// isValidConversationStatus 是更新会话状态时使用的纯校验规则。
// 独立成函数后，无需数据库即可进行单元测试。
func isValidConversationStatus(status string) bool {
	switch status {
	case model.ConversationStatusOpen,
		model.ConversationStatusNeedsHuman,
		model.ConversationStatusHumanActive,
		model.ConversationStatusClosed:
		return true
	}
	return false
}

func (s *AdminService) GetWidgetSettings(ctx context.Context) (*model.WidgetSettings, error) {
	settings, err := s.repos.GetDefaultWidgetSettings(ctx)
	if err == nil && settings.Appearance != nil {
		normalizeIconType(settings.Appearance)
	}
	return settings, err
}

func (s *AdminService) UpdateWidgetSettings(ctx context.Context, settings model.WidgetSettings) (*model.WidgetSettings, error) {
	if settings.AllowedOrigins == nil {
		settings.AllowedOrigins = []string{}
	}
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

func validateIconContent(app *model.WidgetAppearance) error {
	if app.IconType == "preset" {
		validPresets := map[string]bool{
			"chat":     true,
			"bot":      true,
			"headset":  true,
			"sparkles": true,
			"help":     true,
		}
		if !validPresets[app.IconContent] {
			return fmt.Errorf("icon_content must be a supported preset icon")
		}
		return nil
	}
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

func (s *AdminService) AcceptHandoff(ctx context.Context, conversationID string, agentID string) error {
	return s.repos.AcceptHandoff(ctx, conversationID, agentID)
}

func (s *AdminService) CreateAdminMessage(ctx context.Context, conversationID string, content string) (*model.Message, error) {
	content = strings.TrimSpace(content)
	if err := validateMessageContent(content); err != nil {
		return nil, err
	}

	// 检查会话是否存在
	_, err := s.repos.GetConversation(ctx, conversationID)
	if err != nil {
		return nil, fmt.Errorf("conversation not found: %w", err)
	}

	msg, err := s.repos.CreateAdminMessage(ctx, model.Message{
		ConversationID: conversationID,
		Content:        content,
	})
	if err != nil {
		return nil, err
	}

	// 尽力发布管理员消息事件，失败不影响消息入库结果
	if err := s.publisher.PublishMessage(ctx, msg); err != nil {
		slog.Warn("发布管理员消息事件失败",
			"conversation_id", msg.ConversationID,
			"message_id", msg.ID,
			"err", err,
		)
	}

	return msg, nil
}

// validateMessageContent 是管理员消息内容的纯校验规则。
// 独立成函数后，无需数据库即可进行单元测试。
func validateMessageContent(content string) error {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return fmt.Errorf("content cannot be empty")
	}
	if len(trimmed) > 2000 {
		return fmt.Errorf("content must be 2000 characters or less")
	}
	return nil
}

// KnowledgeSearchResult 表示调试页面中的单条 RAG 检索结果。
type KnowledgeSearchResult struct {
	DocumentID    string  `json:"document_id"`
	DocumentTitle string  `json:"document_title"`
	ChunkIndex    int     `json:"chunk_index"`
	HeadingPath   string  `json:"heading_path"`
	ChunkText     string  `json:"chunk_text"`
	Score         float64 `json:"score"`
	MatchType     string  `json:"match_type"`
}

// SearchKnowledge 执行 RAG 混合检索，并返回调试页面需要的完整结果。
func (s *AdminService) SearchKnowledge(ctx context.Context, query string, topK int) ([]KnowledgeSearchResult, error) {
	// 使用 RAG 检索器执行混合检索
	chunks, err := s.retriever.Retrieve(ctx, query, topK)
	if err != nil {
		return nil, fmt.Errorf("retrieve: %w", err)
	}

	results := make([]KnowledgeSearchResult, 0, len(chunks))
	for _, chunk := range chunks {
		results = append(results, KnowledgeSearchResult{
			DocumentID:    chunk.DocumentID,
			DocumentTitle: chunk.DocumentTitle,
			ChunkIndex:    chunk.ChunkIndex,
			HeadingPath:   strings.Join(chunk.HeadingPath, " > "),
			ChunkText:     chunk.Content,
			Score:         chunk.Score,
			MatchType:     chunk.Source,
		})
	}

	return results, nil
}

// GetDashboardStats 获取仪表盘统计数据
func (s *AdminService) GetDashboardStats(ctx context.Context, days int) (*model.DashboardStats, error) {
	return s.repos.GetDashboardStats(ctx, days)
}
