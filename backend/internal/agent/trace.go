package agent

import "time"

// ReasoningTrace captures the step-by-step reasoning process of the agent,
// including memory retrieval, tool calls, and token usage. It's attached to
// the final message and pushed to the frontend for visualization.
type ReasoningTrace struct {
	Steps      []ReasoningStep `json:"steps"`
	TotalTime  int64           `json:"total_time_ms"`
	TokenUsage *TokenUsage     `json:"token_usage,omitempty"`
}

// ReasoningStep represents a single step in the agent's reasoning process.
type ReasoningStep struct {
	Type      string                 `json:"type"` // "intent" | "memory" | "tool" | "reasoning" | "generate"
	Timestamp time.Time              `json:"timestamp"`
	Title     string                 `json:"title"`
	Content   string                 `json:"content"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Duration  int64                  `json:"duration_ms"`
}

// TokenUsage tracks the tokens consumed during AI generation.
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// NewTrace creates a new reasoning trace with an empty step list.
func NewTrace() *ReasoningTrace {
	return &ReasoningTrace{
		Steps: make([]ReasoningStep, 0, 8),
	}
}

// AddStep appends a reasoning step with automatic duration calculation.
func (t *ReasoningTrace) AddStep(stepType, title, content string, data map[string]interface{}) {
	start := time.Now()
	if len(t.Steps) > 0 {
		start = t.Steps[len(t.Steps)-1].Timestamp
	}

	t.Steps = append(t.Steps, ReasoningStep{
		Type:      stepType,
		Timestamp: time.Now(),
		Title:     title,
		Content:   content,
		Data:      data,
		Duration:  time.Since(start).Milliseconds(),
	})
}

// Finalize calculates the total time and sets token usage.
func (t *ReasoningTrace) Finalize(tokenUsage *TokenUsage) {
	if len(t.Steps) > 0 {
		t.TotalTime = time.Since(t.Steps[0].Timestamp).Milliseconds()
	}
	t.TokenUsage = tokenUsage
}
