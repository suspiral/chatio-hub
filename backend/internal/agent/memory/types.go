package memory

import "time"

// MemoryType categorizes the kind of information stored in agent memory.
type MemoryType string

const (
	// MemoryTypeFact stores factual information extracted from conversations.
	// Example: "User's order number is 12345"
	MemoryTypeFact MemoryType = "fact"

	// MemoryTypePreference stores user preferences and choices.
	// Example: "User prefers email communication over phone"
	MemoryTypePreference MemoryType = "preference"

	// MemoryTypeContext stores conversational context for continuity.
	// Example: "User was asking about refund policy"
	MemoryTypeContext MemoryType = "context"
)

// Memory represents a single piece of long-term information extracted from
// conversations. It's embedded for semantic retrieval and scored for importance.
type Memory struct {
	ID             string
	ConversationID string
	Type           MemoryType
	Content        string
	Importance     float64 // 0.0-1.0, higher means more important
	AccessCount    int
	LastAccessedAt *time.Time
	Embedding      []float32
	EmbeddingModel string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// MemoryQuery specifies criteria for retrieving memories.
type MemoryQuery struct {
	ConversationID string
	QueryText      string // For semantic search
	Types          []MemoryType
	MinImportance  float64
	Limit          int
}

// ExtractedMemory represents a memory extracted by the LLM, before persistence.
type ExtractedMemory struct {
	Type       MemoryType `json:"type"`
	Content    string     `json:"content"`
	Importance float64    `json:"importance"`
}
