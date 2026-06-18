package agent

import (
	"context"
	"fmt"
	"strings"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

type Summarizer struct {
	repos      *repository.Repository
	aiProvider ai.Provider
}

func NewSummarizer(repos *repository.Repository, aiProvider ai.Provider) *Summarizer {
	return &Summarizer{
		repos:      repos,
		aiProvider: aiProvider,
	}
}

func (s *Summarizer) ShouldSummarize(ctx context.Context, conversationID string) (bool, error) {
	messages, err := s.repos.ListRecentMessages(ctx, conversationID, 100)
	if err != nil {
		return false, err
	}

	if len(messages) < 15 {
		return false, nil
	}

	summary, err := s.repos.GetConversationSummary(ctx, conversationID)
	if err != nil {
		return true, nil
	}

	newMessageCount := 0
	for _, msg := range messages {
		if msg.ID == summary.CoveredUntilMessageID {
			break
		}
		newMessageCount++
	}

	return newMessageCount >= 10, nil
}

func (s *Summarizer) GenerateSummary(ctx context.Context, conversationID string) error {
	messages, err := s.repos.ListRecentMessages(ctx, conversationID, 50)
	if err != nil {
		return err
	}

	if len(messages) == 0 {
		return nil
	}

	settings, err := s.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return err
	}

	var transcript strings.Builder
	for _, msg := range messages {
		role := "访客"
		if msg.SenderType == model.MessageSenderAssistant {
			role = "客服"
		}
		transcript.WriteString(fmt.Sprintf("%s: %s\n", role, msg.Content))
	}

	prompt := fmt.Sprintf("请总结以下对话的核心内容（200字以内）：\n\n%s", transcript.String())

	resp, err := s.aiProvider.GenerateReply(ctx, ai.GenerateReplyRequest{
		ProviderSettings: *settings,
		SystemPrompt:     "你是对话摘要助手，擅长提取关键信息。",
		FAQContext:       []model.FAQ{},
		History:          []ai.Message{},
		CurrentMessage:   prompt,
	})
	if err != nil {
		return fmt.Errorf("generate summary: %w", err)
	}

	lastMessageID := messages[len(messages)-1].ID
	summary := model.ConversationSummary{
		ConversationID:        conversationID,
		Summary:               resp.Content,
		CoveredUntilMessageID: lastMessageID,
		MessageCount:          len(messages),
	}

	return s.repos.SaveConversationSummary(ctx, summary)
}
