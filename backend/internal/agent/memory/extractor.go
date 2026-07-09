package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/repository"
)

// Extractor analyzes conversations and extracts important information as memories.
type Extractor struct {
	aiProvider ai.Provider
	embedder   embedding.Embedder
	repos      *repository.Repository
}

// NewExtractor creates a new memory extractor.
func NewExtractor(aiProvider ai.Provider, embedder embedding.Embedder, repos *repository.Repository) *Extractor {
	return &Extractor{
		aiProvider: aiProvider,
		embedder:   embedder,
		repos:      repos,
	}
}

// Extract analyzes recent messages and extracts memories using LLM.
func (e *Extractor) Extract(ctx context.Context, conversationID string, messages []model.Message) ([]Memory, error) {
	if len(messages) == 0 {
		return nil, nil
	}

	// Build conversation transcript
	var transcript strings.Builder
	for _, msg := range messages {
		role := "访客"
		if msg.SenderType == model.MessageSenderAssistant {
			role = "助手"
		} else if msg.SenderType == model.MessageSenderAdmin {
			role = "客服"
		}
		transcript.WriteString(fmt.Sprintf("%s: %s\n", role, msg.Content))
	}

	// Get AI settings
	settings, err := e.repos.GetAIProviderSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("get ai settings: %w", err)
	}

	// Extract memories using LLM
	systemPrompt := `你是记忆提取助手。分析对话,提取重要信息。

记忆类型:
- fact: 事实信息 (订单号、产品名、日期等)
- preference: 用户偏好 (喜欢/不喜欢什么)
- context: 上下文信息 (讨论的主题、问题)

重要性评分 (0.0-1.0):
- 0.9-1.0: 关键信息 (订单号、账号信息)
- 0.7-0.8: 重要信息 (用户偏好、主要问题)
- 0.5-0.6: 一般信息 (讨论的主题)
- < 0.5: 不重要,不需要记录

输出 JSON 数组,只包含值得记录的信息:
[
  {"type":"fact","content":"用户订单号是12345","importance":0.9},
  {"type":"preference","content":"用户不喜欢电话联系","importance":0.8}
]

如果没有值得记录的信息,返回空数组 []`

	prompt := fmt.Sprintf("分析以下对话,提取值得长期记忆的信息:\n\n%s\n\n输出JSON:", transcript.String())

	resp, err := e.aiProvider.GenerateReply(ctx, ai.GenerateReplyRequest{
		ProviderSettings: *settings,
		SystemPrompt:     systemPrompt,
		History:          []ai.Message{},
		CurrentMessage:   prompt,
	})
	if err != nil {
		return nil, fmt.Errorf("llm extract: %w", err)
	}

	// Parse JSON response
	content := strings.TrimSpace(resp.Content)
	// LLM might wrap JSON in markdown code blocks
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var extracted []ExtractedMemory
	if err := json.Unmarshal([]byte(content), &extracted); err != nil {
		// If parsing fails, try to extract JSON array from text
		start := strings.Index(content, "[")
		end := strings.LastIndex(content, "]")
		if start >= 0 && end > start {
			jsonPart := content[start : end+1]
			if err := json.Unmarshal([]byte(jsonPart), &extracted); err != nil {
				return nil, fmt.Errorf("parse extracted memories: %w (content: %s)", err, content)
			}
		} else {
			return nil, fmt.Errorf("parse extracted memories: %w (content: %s)", err, content)
		}
	}

	// Convert to Memory objects with embeddings
	var memories []Memory
	now := time.Now()
	embeddingModel := e.embedder.ModelName()

	for _, ext := range extracted {
		// Skip if importance is too low
		if ext.Importance < 0.5 {
			continue
		}

		// Generate embedding for the memory content
		emb, err := e.embedder.Embed(ctx, ext.Content)
		if err != nil {
			// Log error but continue with other memories
			fmt.Printf("warning: failed to embed memory: %v\n", err)
			continue
		}

		memory := Memory{
			ID:             repository.NewID(),
			ConversationID: conversationID,
			Type:           ext.Type,
			Content:        ext.Content,
			Importance:     ext.Importance,
			AccessCount:    0,
			Embedding:      emb,
			EmbeddingModel: embeddingModel,
			CreatedAt:      now,
			UpdatedAt:      now,
		}

		memories = append(memories, memory)
	}

	return memories, nil
}

// ExtractAndSave is a convenience method that extracts and persists memories.
func (e *Extractor) ExtractAndSave(ctx context.Context, store *Store, conversationID string, messages []model.Message) error {
	memories, err := e.Extract(ctx, conversationID, messages)
	if err != nil {
		return err
	}

	for _, mem := range memories {
		if err := store.Save(ctx, mem); err != nil {
			return fmt.Errorf("save memory: %w", err)
		}
	}

	return nil
}
