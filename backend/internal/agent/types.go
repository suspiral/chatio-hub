package agent

import (
	"context"
	"encoding/json"
	"time"

	"chatio-hub/backend/internal/model"
)

type Tool interface {
	Name() string
	Description() string
	Schema() json.RawMessage
	Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error)
}

type ToolResult struct {
	Success  bool
	Content  string
	Error    string
	Metadata map[string]any // 工具执行的结构化元数据，会写入轨迹
}

type Message struct {
	Role    string
	Content string
}

type Context struct {
	SystemPrompt    string
	RecentMessages  []Message
	CurrentMessage  string
	ToolResults     []ToolResult
	EstimatedTokens int
}

// RunRequest 包含 Agent 运行所需的完整输入
// Worker 负责加载所有数据并传递给 Runtime
type RunRequest struct {
	ConversationID     string                   // 会话 ID
	CurrentMessage     model.Message            // 当前消息完整对象
	RecentMessages     []model.Message          // 历史消息（不包含当前消息）
	AIProviderSettings model.AIProviderSettings // AI 模型配置
	StreamObserver     ReplyStreamObserver      // 可选：接收最终回答的安全文本增量
}

type RunResult struct {
	Reply          string
	ToolCalls      []ToolCall
	InputTokens    int
	OutputTokens   int
	LatencyMS      int
	Error          error
	ReasoningTrace *ReasoningTrace
}

type ToolCall struct {
	Name      string
	Input     json.RawMessage
	Output    *ToolResult
	LatencyMS int
	Error     string
}

type Step struct {
	Index     int
	Type      string
	ToolName  string
	Input     json.RawMessage
	Output    json.RawMessage
	Status    string
	LatencyMS int
	CreatedAt time.Time
}
