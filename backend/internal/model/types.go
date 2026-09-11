package model

import "time"

const (
	ConversationStatusOpen        = "open"
	ConversationStatusPending     = "pending"
	ConversationStatusNeedsHuman  = "needs_human"
	ConversationStatusHumanActive = "human_active"
	ConversationStatusClosed      = "closed"

	ChannelWebWidget = "web_widget"

	MessageSenderVisitor   = "visitor"
	MessageSenderAssistant = "assistant"
	MessageSenderAdmin     = "admin"
	MessageSenderSystem    = "system"

	MessageStatusSent   = "sent"
	MessageStatusFailed = "failed"
)

type Conversation struct {
	ID                 string     `json:"id"`
	SiteKey            string     `json:"site_key"`
	VisitorID          string     `json:"visitor_id"`
	Channel            string     `json:"channel"`
	Status             string     `json:"status"`
	Title              string     `json:"title"`
	AssignedTo         *string    `json:"assigned_to,omitempty"`
	HandoffRequestedAt *time.Time `json:"handoff_requested_at,omitempty"`
	HandoffReason      *string    `json:"handoff_reason,omitempty"`
	LastMessage        string     `json:"last_message,omitempty"`
	LastMessageAt      *time.Time `json:"last_message_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Message struct {
	ID               string          `json:"id"`
	ConversationID   string          `json:"conversation_id"`
	SenderType       string          `json:"sender_type"`
	Content          string          `json:"content"`
	Status           string          `json:"status"`
	ExternalID       *string         `json:"external_id,omitempty"`
	ReplyToMessageID *string         `json:"reply_to_message_id,omitempty"`
	ReasoningTrace   *ReasoningTrace `json:"reasoning_trace,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// ReasoningTrace captures the agent's full execution trace (admin-only)
type ReasoningTrace struct {
	Steps      []ReasoningStep `json:"steps"`
	TotalTime  int64           `json:"total_time_ms"`
	TokenUsage *TokenUsage     `json:"token_usage,omitempty"`
}

// ReasoningStep represents a single reasoning step (admin-only)
type ReasoningStep struct {
	Type      string                 `json:"type"` // "intent" | "memory" | "tool" | "reasoning" | "generate"
	Timestamp time.Time              `json:"timestamp"`
	Title     string                 `json:"title"`
	Content   string                 `json:"content"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Duration  int64                  `json:"duration_ms"`
}

// PublicProcessingTrace 是提供给 Widget 访客的脱敏执行轨迹。
type PublicProcessingTrace struct {
	Steps     []PublicProcessingStep `json:"steps"`
	TotalTime int64                  `json:"total_time_ms"`
}

// PublicProcessingStep 是可以安全公开给访客的单个处理步骤。
type PublicProcessingStep struct {
	Type     string `json:"type"` // "understanding" | "search" | "tool" | "generating"
	Title    string `json:"title"`
	ToolName string `json:"tool_name,omitempty"` // 仅公开白名单中的工具名，不包含参数和结果
	Status   string `json:"status"`              // "success" | "failed" | "skipped"
	Summary  string `json:"summary"`             // 面向访客的摘要，不包含内部数据
	Duration int64  `json:"duration_ms"`
}

// TokenUsage tracks token consumption
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Document is a unit of knowledge (a pasted doc, an uploaded file, an API-fetched
// page) that gets split into KnowledgeChunk rows for retrieval. The original
// content is kept so the document can be re-chunked if the chunker changes.
type Document struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	SourceType string    `json:"source_type"` // manual | upload | api
	SourceURL  string    `json:"source_url,omitempty"`
	Content    string    `json:"content,omitempty"`
	Status     string    `json:"status"` // pending | indexing | indexed | failed
	ChunkCount int       `json:"chunk_count"`
	Error      string    `json:"error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// KnowledgeChunk is a chunk of a Document
type KnowledgeChunk struct {
	ID          string    `json:"id"`
	DocumentID  string    `json:"document_id"`
	Content     string    `json:"content"`
	ChunkIndex  int       `json:"chunk_index"`
	TokenCount  int       `json:"token_count"`
	CreatedAt   time.Time `json:"created_at"`
	HeadingPath []string  `json:"heading_path,omitempty"`
}

type WidgetAppearance struct {
	WelcomeMessage  string  `json:"welcome_message"`
	Placeholder     string  `json:"placeholder"`
	Avatar          string  `json:"avatar"`
	BotName         string  `json:"bot_name"`
	ThemeMode       string  `json:"theme_mode"`
	LauncherType    string  `json:"launcher_type"`
	PanelLayout     string  `json:"panel_layout"`
	Size            int     `json:"size"`
	Position        string  `json:"position"`
	BackgroundStyle string  `json:"background_style"`
	EnableRotation  bool    `json:"enable_rotation"`
	RotationSpeed   float64 `json:"rotation_speed"`
	RotationText    string  `json:"rotation_text"`
	IconType        string  `json:"icon_type"`    // "text" | "preset"
	IconContent     string  `json:"icon_content"` // text mark or preset icon key
	PrimaryColor    string  `json:"primary_color"`
}

type WidgetSettings struct {
	ID             string            `json:"id"`
	SiteKey        string            `json:"site_key"`
	SiteName       string            `json:"site_name"`
	PrimaryColor   string            `json:"primary_color"`
	Position       string            `json:"position"`
	LauncherStyle  string            `json:"launcher_style"`
	RotatingText   string            `json:"rotating_text"`
	Language       string            `json:"language"`
	AllowedOrigins []string          `json:"allowed_origins"`
	Appearance     *WidgetAppearance `json:"appearance,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	WelcomeMessage string            `json:"welcome_message"`
}

type HandoffEvent struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	RequestedBy    string    `json:"requested_by"`
	Reason         string    `json:"reason"`
	AssignedTo     *string   `json:"assigned_to,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AIProviderSettings struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ProviderType string `json:"provider_type"`
	BaseURL      string `json:"base_url"`
	// APIKey is accepted on writes but never returned by JSON responses.
	APIKey          string            `json:"-"`
	Model           string            `json:"model"`
	Headers         map[string]string `json:"headers,omitempty"`
	RequestTemplate map[string]any    `json:"request_template,omitempty"`
	ResponsePath    string            `json:"response_path,omitempty"`
	TimeoutSeconds  int               `json:"timeout_seconds"`
	Enabled         bool              `json:"enabled"`
	IsDefault       bool              `json:"is_default"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// DashboardStats 仪表盘统计数据
type DashboardStats struct {
	GeneratedAt string           `json:"generatedAt"`
	Timezone    string           `json:"timezone"`
	Days        int              `json:"days"`
	Summary     DashboardSummary `json:"summary"`
	Trend       []DailyTrend     `json:"trend"`
	Pending     []PendingHandoff `json:"pending"`
	Knowledge   KnowledgeStats   `json:"knowledge"`
}

// DashboardSummary 汇总指标
type DashboardSummary struct {
	Conversations      int  `json:"conversations"`
	VisitorMessages    int  `json:"visitorMessages"`
	RepliesSucceeded   int  `json:"repliesSucceeded"`
	RepliesFailed      int  `json:"repliesFailed"`
	FirstTokenMedianMs *int `json:"firstTokenMedianMs"`
	CompletionMedianMs *int `json:"completionMedianMs"`
}

// DailyTrend 每日趋势
type DailyTrend struct {
	Date            string `json:"date"`
	Conversations   int    `json:"conversations"`
	VisitorMessages int    `json:"visitorMessages"`
}

// PendingHandoff 待接管会话
type PendingHandoff struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	Preview        string  `json:"preview"`
	WaitingMinutes float64 `json:"waitingMinutes"`
}

// KnowledgeStats 知识库状态统计
type KnowledgeStats struct {
	Total    int `json:"total"`
	Indexed  int `json:"indexed"`
	Indexing int `json:"indexing"`
	Failed   int `json:"failed"`
}

// SearchResult 保留原有知识检索返回契约。
type SearchResult struct {
	DocumentID    string   `json:"document_id"`
	DocumentTitle string   `json:"document_title"`
	HeadingPath   []string `json:"heading_path,omitempty"`
	ChunkIndex    int      `json:"chunk_index"`
	Content       string   `json:"content"`
	Score         float64  `json:"score"`  // normalized 0-1, higher is better
	Source        string   `json:"source"` // vector | keyword | hybrid
}
