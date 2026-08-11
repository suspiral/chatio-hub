package agent

import (
	"context"
	"fmt"
	"strings"

	"chatio-hub/backend/internal/agent/memory"
	"chatio-hub/backend/internal/model"
)

type ContextManager struct {
	maxRecentMessages int
	tokenBudget       TokenBudget
}

type TokenBudget struct {
	SystemPrompt   int
	Summary        int
	Knowledge      int
	RecentMessages int
	ToolResults    int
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
	agentCtx.LongTermMemories = cm.selectMemories(req.LongTermMemories)
	agentCtx.RecentMessages = cm.selectRecentMessages(req.Messages, cm.maxRecentMessages)

	agentCtx.EstimatedTokens = cm.estimate(agentCtx)
	return agentCtx, nil
}

type BuildContextRequest struct {
	CurrentMessage   string
	Messages         []model.Message
	Knowledge        []model.FAQ
	Summary          string
	LongTermMemories []memory.Memory
}

func (cm *ContextManager) buildSystemPrompt() string {
	return `你是网站客服助手。

**核心原则**:
1. 回答要简洁、准确、礼貌
2. 优先使用知识库和历史记忆中的信息
3. 如果知识库没有答案,不要编造
4. 产品功能、API、计费、限流、错误码和故障排查问题，必须先搜索知识库
5. 不要在搜索知识库之前因为“不确定”而转人工
6. 得到工具结果后优先直接作答；只有结果明显缺少关键部分时，才换一个更精确的查询补充搜索一次
7. 不得向用户输出 tool_calls、DSML 或任何内部工具协议标签

**推理方式**:
- 分析用户问题的核心需求
- 检查是否需要调用工具获取信息
- 根据已有信息组织清晰的回答

**长期记忆**: 如果系统提供了用户的历史偏好或重要信息,优先参考这些记忆。`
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

func (cm *ContextManager) selectMemories(memories []memory.Memory) []MemoryItem {
	var items []MemoryItem
	for _, mem := range memories {
		// Already filtered and ranked by retriever, just convert
		items = append(items, MemoryItem{
			Type:       string(mem.Type),
			Content:    mem.Content,
			Importance: mem.Importance,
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
	for _, mem := range ctx.LongTermMemories {
		total += len(mem.Content) / 4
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

	if len(ctx.LongTermMemories) > 0 {
		parts = append(parts, "用户历史记忆：")
		for _, mem := range ctx.LongTermMemories {
			memType := ""
			switch mem.Type {
			case "fact":
				memType = "事实"
			case "preference":
				memType = "偏好"
			case "context":
				memType = "上下文"
			}
			parts = append(parts, fmt.Sprintf("[%s] %s", memType, mem.Content))
		}
	}

	if len(ctx.Knowledge) > 0 {
		parts = append(parts, "知识库：")
		for _, k := range ctx.Knowledge {
			parts = append(parts, fmt.Sprintf("Q: %s\nA: %s", k.Question, k.Answer))
		}
	}

	return strings.Join(parts, "\n\n")
}
