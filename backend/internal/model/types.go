package model

import "time"

const (
	ConversationStatusOpen        = "open"
	ConversationStatusPending     = "pending"
	ConversationStatusNeedsHuman  = "needs_human"
	ConversationStatusHumanActive = "human_active"
	ConversationStatusResolved       = "resolved"
	ConversationStatusHandoff        = "handoff"
	ConversationStatusPendingHandoff = "pending_handoff"
	ConversationStatusClosed         = "closed"

	ChannelWebWidget = "web_widget"

	MessageSenderVisitor   = "visitor"
	MessageSenderAssistant = "assistant"
	MessageSenderAdmin     = "admin"
	MessageSenderSystem    = "system"

	MessageStatusSent   = "sent"
	MessageStatusFailed = "failed"

	TicketCategoryOrder     = "order"
	TicketCategoryRefund    = "refund"
	TicketCategoryComplaint = "complaint"
	TicketCategoryTechnical = "technical"
	TicketCategoryOther     = "other"

	TicketPriorityLow    = "low"
	TicketPriorityNormal = "normal"
	TicketPriorityHigh   = "high"
	TicketPriorityUrgent = "urgent"

	TicketStatusOpen       = "open"
	TicketStatusInProgress = "in_progress"
	TicketStatusResolved   = "resolved"
	TicketStatusClosed     = "closed"
)

type Conversation struct {
	ID                   string     `json:"id"`
	VisitorID            string     `json:"visitor_id"`
	Channel              string     `json:"channel"`
	Status               string     `json:"status"`
	Title                string     `json:"title"`
	AssignedTo           *string    `json:"assigned_to,omitempty"`
	HandoffRequestedAt   *time.Time `json:"handoff_requested_at,omitempty"`
	HandoffReason        *string    `json:"handoff_reason,omitempty"`
	LastMessage          string     `json:"last_message,omitempty"`
	LastMessageAt        *time.Time `json:"last_message_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type Message struct {
	ID               string    `json:"id"`
	ConversationID   string    `json:"conversation_id"`
	SenderType       string    `json:"sender_type"`
	Content          string    `json:"content"`
	Status           string    `json:"status"`
	ExternalID       *string   `json:"external_id,omitempty"`
	ReplyToMessageID *string   `json:"reply_to_message_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type FAQ struct {
	ID        string    `json:"id"`
	Question  string    `json:"question"`
	Answer    string    `json:"answer"`
	Keywords  []string  `json:"keywords"`
	Enabled   bool      `json:"enabled"`
	Priority  int       `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type APILog struct {
	ID             string    `json:"id"`
	ConversationID *string   `json:"conversation_id,omitempty"`
	MessageID      *string   `json:"message_id,omitempty"`
	Provider       string    `json:"provider"`
	Model          string    `json:"model"`
	Status         string    `json:"status"`
	LatencyMS      int       `json:"latency_ms"`
	InputTokens    int       `json:"input_tokens"`
	OutputTokens   int       `json:"output_tokens"`
	ErrorCode      *string   `json:"error_code,omitempty"`
	ErrorMessage   *string   `json:"error_message,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type WidgetAppearance struct {
	LauncherType    string  `json:"launcher_type"`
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
	WelcomeMessage string            `json:"welcome_message"`
	PrimaryColor   string            `json:"primary_color"`
	Position       string            `json:"position"`
	LauncherStyle  string            `json:"launcher_style"`
	RotatingText   string            `json:"rotating_text"`
	Language       string            `json:"language"`
	AllowedOrigins []string          `json:"allowed_origins"`
	Appearance     *WidgetAppearance `json:"appearance,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type ConversationSummary struct {
	ID                    string    `json:"id"`
	ConversationID        string    `json:"conversation_id"`
	Summary               string    `json:"summary"`
	CoveredUntilMessageID string    `json:"covered_until_message_id"`
	MessageCount          int       `json:"message_count"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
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

type Ticket struct {
	ID             string     `json:"id"`
	TicketNumber   string     `json:"ticket_number"`
	ConversationID *string    `json:"conversation_id,omitempty"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Category       string     `json:"category"`
	Priority       string     `json:"priority"`
	Status         string     `json:"status"`
	CreatedBy      string     `json:"created_by"`
	AssignedTo     *string    `json:"assigned_to,omitempty"`
	AssignedAt     *time.Time `json:"assigned_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy     *string    `json:"resolved_by,omitempty"`
	Resolution     string     `json:"resolution,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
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
