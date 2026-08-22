package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/rag"
	"chatio-hub/backend/internal/repository"
)

type AdminService struct {
	repos           *repository.Repository
	redis           *redis.Client
	embeddingClient embedding.Embedder
	retriever       *rag.Retriever
}

func NewAdminService(repos *repository.Repository, redis *redis.Client, embeddingClient embedding.Embedder) *AdminService {
	return &AdminService{
		repos:           repos,
		redis:           redis,
		embeddingClient: embeddingClient,
		retriever:       rag.NewRetriever(repos, embeddingClient),
	}
}

func (s *AdminService) ListFAQs(ctx context.Context, page int, pageSize int, keyword string, enabled *bool) ([]model.FAQ, int, error) {
	return s.repos.ListFAQs(ctx, page, pageSize, keyword, enabled)
}

func (s *AdminService) CreateFAQ(ctx context.Context, faq model.FAQ) (*model.FAQ, error) {
	created, err := s.repos.CreateFAQ(ctx, faq)
	if err != nil {
		return nil, err
	}

	// Generate embedding asynchronously
	if s.embeddingClient != nil {
		go s.generateFAQEmbedding(context.Background(), created.ID, created.Question+" "+created.Answer)
	}

	return created, nil
}

func (s *AdminService) UpdateFAQ(ctx context.Context, faq model.FAQ) (*model.FAQ, error) {
	updated, err := s.repos.UpdateFAQ(ctx, faq)
	if err != nil {
		return nil, err
	}

	// Regenerate embedding asynchronously
	if s.embeddingClient != nil {
		go s.generateFAQEmbedding(context.Background(), updated.ID, updated.Question+" "+updated.Answer)
	}

	return updated, nil
}

func (s *AdminService) generateFAQEmbedding(ctx context.Context, faqID string, text string) {
	vec, err := s.embeddingClient.Embed(ctx, text)
	if err != nil {
		slog.Error("generate faq embedding failed", "faq_id", faqID, "err", err)
		return
	}

	if err := s.repos.UpdateFAQEmbedding(ctx, faqID, vec, s.embeddingClient.ModelName(), len(vec)); err != nil {
		slog.Error("update faq embedding failed", "faq_id", faqID, "err", err)
	}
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

// isValidConversationStatus is the pure validation rule used by
// UpdateConversationStatus. Extracted so it can be unit-tested without a DB.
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

func (s *AdminService) ListTickets(ctx context.Context, page int, pageSize int, status string, assignedTo string) ([]model.Ticket, int, error) {
	return s.repos.ListTickets(ctx, page, pageSize, status, assignedTo)
}

func (s *AdminService) GetTicket(ctx context.Context, id string) (*model.Ticket, error) {
	return s.repos.GetTicket(ctx, id)
}

func (s *AdminService) CreateTicket(ctx context.Context, ticket model.Ticket) (*model.Ticket, error) {
	return s.repos.CreateTicket(ctx, ticket)
}

func (s *AdminService) UpdateTicketStatus(ctx context.Context, id string, status string) (*model.Ticket, error) {
	if !isValidTicketStatus(status) {
		return nil, fmt.Errorf("invalid ticket status: %s", status)
	}
	return s.repos.UpdateTicket(ctx, id, map[string]interface{}{"status": status})
}

// isValidTicketStatus is the whitelist for ticket status transitions, mirroring
// the conversation status guard. Without it the admin API would persist any
// arbitrary string into tickets.status.
func isValidTicketStatus(status string) bool {
	switch status {
	case model.TicketStatusOpen,
		model.TicketStatusInProgress,
		model.TicketStatusResolved,
		model.TicketStatusClosed:
		return true
	}
	return false
}

func (s *AdminService) AssignTicket(ctx context.Context, id string, assignedTo string) (*model.Ticket, error) {
	updates := map[string]interface{}{
		"assigned_to": assignedTo,
		// time.Time is marshalled by pgx into a proper timestamptz value. The old
		// code passed the string "now()" as a parameter, which PG rejects with
		// "invalid input syntax for type timestamp" because parameterized values
		// are data, not SQL functions — so /tickets/:id/assign always 500'd.
		"assigned_at": time.Now(),
	}
	return s.repos.UpdateTicket(ctx, id, updates)
}

func (s *AdminService) ResolveTicket(ctx context.Context, id string, resolvedBy string, resolution string) (*model.Ticket, error) {
	updates := map[string]interface{}{
		"status":      model.TicketStatusResolved,
		"resolved_at": time.Now(),
		"resolved_by": resolvedBy,
		"resolution":  resolution,
	}
	return s.repos.UpdateTicket(ctx, id, updates)
}

func (s *AdminService) CreateAdminMessage(ctx context.Context, conversationID string, content string) (*model.Message, error) {
	content = strings.TrimSpace(content)
	if err := validateMessageContent(content); err != nil {
		return nil, err
	}

	// Check conversation exists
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

	// Publish message push event for WebSocket
	PublishMessagePush(ctx, s.redis, msg, nil)

	return msg, nil
}

// validateMessageContent is the pure validation rule for admin-authored message
// content. Extracted so it can be unit-tested without a DB.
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

// KnowledgeSearchResult represents a single RAG retrieval result for the playground.
type KnowledgeSearchResult struct {
	DocumentID    string  `json:"document_id"`
	DocumentTitle string  `json:"document_title"`
	ChunkIndex    int     `json:"chunk_index"`
	HeadingPath   string  `json:"heading_path"`
	ChunkText     string  `json:"chunk_text"`
	Score         float64 `json:"score"`
	MatchType     string  `json:"match_type"`
}

// SearchKnowledge performs RAG hybrid retrieval and returns enriched results for the playground.
func (s *AdminService) SearchKnowledge(ctx context.Context, query string, topK int) ([]KnowledgeSearchResult, error) {
	// Use the RAG retriever for hybrid search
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
