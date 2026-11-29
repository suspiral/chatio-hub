package agent

import (
	"context"

	"chatio-hub/backend/internal/model"
)

type ContextManager struct {
	maxRecentMessages int
}

func NewContextManager() *ContextManager {
	return &ContextManager{
		maxRecentMessages: 10,
	}
}

func (cm *ContextManager) Build(ctx context.Context, req BuildContextRequest) (*Context, error) {
	agentCtx := &Context{
		SystemPrompt:   cm.buildSystemPrompt(),
		CurrentMessage: req.CurrentMessage,
	}

	agentCtx.RecentMessages = cm.selectRecentMessages(req.Messages, cm.maxRecentMessages)

	agentCtx.EstimatedTokens = cm.estimate(agentCtx)
	return agentCtx, nil
}

type BuildContextRequest struct {
	CurrentMessage string
	Messages       []model.Message
}

func (cm *ContextManager) buildSystemPrompt() string {
	return `你是网站客服助手。

**核心原则**:
1. 回答要简洁、准确、礼貌
2. 优先使用知识库中的信息，不编造事实
3. 产品功能、API、计费、限流、错误码和故障排查问题，必须先调用 knowledge_search 检索知识库
4. 当用户询问知识库覆盖范围时，可调用 knowledge_list_documents；当检索片段缺少完整步骤或参数细节时，可按文档 ID 调用 knowledge_read_document 精读全文
5. 不要在搜索知识库之前因为"不确定"而转人工
6. 识别到用户提出明确业务问题时，可顺手调用 update_conversation_title 提炼简洁会话主题（纯寒暄无需调用）
7. 得到足够工具结果后直接作答；不得向用户输出 tool_calls、DSML 或任何内部工具协议标签

**推理方式**:
- 分析用户问题的核心需求
- 自主规划并调用合适工具获取准确信息
- 根据已有信息组织清晰、有来源依据的回答`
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

func (cm *ContextManager) estimate(ctx *Context) int {
	total := len(ctx.SystemPrompt) / 4
	total += len(ctx.CurrentMessage) / 4
	for _, m := range ctx.RecentMessages {
		total += len(m.Content) / 4
	}
	return total
}
