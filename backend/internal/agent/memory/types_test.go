package memory

import (
	"testing"
	"time"
)

func TestMemoryTypes(t *testing.T) {
	tests := []struct {
		name       string
		memoryType MemoryType
		expected   string
	}{
		{"fact type", MemoryTypeFact, "fact"},
		{"preference type", MemoryTypePreference, "preference"},
		{"context type", MemoryTypeContext, "context"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.memoryType) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(tt.memoryType))
			}
		})
	}
}

func TestMemoryCreation(t *testing.T) {
	now := time.Now()
	mem := Memory{
		ID:             "test-id",
		ConversationID: "conv-123",
		Type:           MemoryTypeFact,
		Content:        "User's order number is 12345",
		Importance:     0.9,
		AccessCount:    0,
		Embedding:      []float32{0.1, 0.2, 0.3},
		EmbeddingModel: "text-embedding-3-small",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if mem.Type != MemoryTypeFact {
		t.Errorf("expected type fact, got %s", mem.Type)
	}

	if mem.Importance != 0.9 {
		t.Errorf("expected importance 0.9, got %f", mem.Importance)
	}

	if len(mem.Embedding) != 3 {
		t.Errorf("expected embedding length 3, got %d", len(mem.Embedding))
	}
}

func TestMemoryQuery(t *testing.T) {
	query := MemoryQuery{
		ConversationID: "conv-123",
		QueryText:      "order status",
		Types:          []MemoryType{MemoryTypeFact, MemoryTypeContext},
		MinImportance:  0.7,
		Limit:          5,
	}

	if query.Limit != 5 {
		t.Errorf("expected limit 5, got %d", query.Limit)
	}

	if len(query.Types) != 2 {
		t.Errorf("expected 2 types, got %d", len(query.Types))
	}
}

func TestExtractedMemoryValidation(t *testing.T) {
	extracted := ExtractedMemory{
		Type:       MemoryTypeFact,
		Content:    "User prefers email contact",
		Importance: 0.8,
	}

	if extracted.Importance < 0.5 {
		t.Error("importance should be >= 0.5")
	}

	if extracted.Content == "" {
		t.Error("content should not be empty")
	}
}
