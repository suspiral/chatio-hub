package agent

import (
	"context"
	"fmt"
	"strings"

	"chatio-hub/backend/internal/model"
)

type ContextManager struct {
	maxRecentMessages int
	tokenBudget       TokenBudget
}

type TokenBudget struct {
	SystemPrompt    int
	Summary         int
	Knowledge       int
	RecentMessages  int
	ToolResults     int
}

func NewContextManager() *ContextManager {
	return &ContextManager{
		maxRecentMessages: 10,
		tokenBudget: TokenBudget{
			SystemPrompt:   500,
			Summary:        800,
			Knowledge:      1500,
			RecentMessages: 2500,
			ToolResults:    1000,
		},
	}
}

func (cm *ContextManager) Build(ctx context.Context, req BuildContextRequest) (*Context, error) {
	agentCtx := &Context{
		SystemPrompt:   cm.buildSystemPrompt(),
		CurrentMessage: req.CurrentMessage,
	}

	if req.Summary != "" {
		agentCtx.Summary = cm.truncate(req.Summary, cm.tokenBudget.Summary)
	}

	agentCtx.Knowledge = cm.selectKnowledge(req.Knowledge, cm.tokenBudget.Knowledge)
	agentCtx.RecentMessages = cm.selectRecentMessages(req.Messages, cm.maxRecentMessages)

	agentCtx.EstimatedTokens = cm.estimate(agentCtx)
	return agentCtx, nil
}

type BuildContextRequest struct {
	CurrentMessage string
	Messages       []model.Message
	Knowledge      []model.FAQ
	Summary        string
}

func (cm *ContextManager) buildSystemPrompt() string {
	return "你是网站客服助手。回答要简洁、准确、礼貌；如果知识库没有答案，不要编造。"
}

func (cm *ContextManager) selectKnowledge(faqs []model.FAQ, budget int) []KnowledgeItem {
	var items []KnowledgeItem
	for _, faq := range faqs {
		if len(items) >= 3 {
			break
		}
		items = append(items, KnowledgeItem{
			Question: faq.Question,
			Answer:   faq.Answer,
			Score:    1.0,
		})
	}
	return items
}

func (cm *ContextManager) selectRecentMessages(messages []model.Message, maxCount int) []Message {
	var result []Message
	count := 0
	for i := len(messages) - 1; i >= 0 && count < maxCount; i-- {
		msg := messages[i]
		role := "user"
		if msg.SenderType == model.MessageSenderAssistant {
			role = "assistant"
		}
		result = append([]Message{{Role: role, Content: msg.Content}}, result...)
		count++
	}
	return result
}

func (cm *ContextManager) truncate(text string, budget int) string {
	estimated := len(text) / 4
	if estimated <= budget {
		return text
	}
	targetChars := budget * 4
	if len(text) <= targetChars {
		return text
	}
	return text[:targetChars] + "..."
}

func (cm *ContextManager) estimate(ctx *Context) int {
	total := len(ctx.SystemPrompt) / 4
	total += len(ctx.Summary) / 4
	total += len(ctx.CurrentMessage) / 4
	for _, k := range ctx.Knowledge {
		total += (len(k.Question) + len(k.Answer)) / 4
	}
	for _, m := range ctx.RecentMessages {
		total += len(m.Content) / 4
	}
	return total
}

func (cm *ContextManager) FormatForAI(ctx *Context) string {
	var parts []string

	if ctx.Summary != "" {
		parts = append(parts, fmt.Sprintf("对话摘要：%s", ctx.Summary))
	}

	if len(ctx.Knowledge) > 0 {
		parts = append(parts, "知识库：")
		for _, k := range ctx.Knowledge {
			parts = append(parts, fmt.Sprintf("Q: %s\nA: %s", k.Question, k.Answer))
		}
	}

	return strings.Join(parts, "\n\n")
}
