package agent

import (
	"context"
	"encoding/json"
	"time"
)

type Tool interface {
	Name() string
	Description() string
	Schema() json.RawMessage
	Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error)
}

type ToolResult struct {
	Success bool
	Content string
	Error   string
}

type Message struct {
	Role    string
	Content string
}

type Context struct {
	SystemPrompt     string
	Summary          string
	Knowledge        []KnowledgeItem
	LongTermMemories []MemoryItem
	RecentMessages   []Message
	CurrentMessage   string
	ToolResults      []ToolResult
	EstimatedTokens  int
}

type KnowledgeItem struct {
	Question string
	Answer   string
	Score    float64
}

type MemoryItem struct {
	Type       string
	Content    string
	Importance float64
}

type RunRequest struct {
	ConversationID string
	MessageID      string
	VisitorMessage string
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
