package memory

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"chatio-hub/backend/internal/embedding"
)

// Retriever finds relevant memories for a given context using semantic search
// and recency/importance scoring.
type Retriever struct {
	store    *Store
	embedder embedding.Embedder
}

// NewRetriever creates a new memory retriever.
func NewRetriever(store *Store, embedder embedding.Embedder) *Retriever {
	return &Retriever{
		store:    store,
		embedder: embedder,
	}
}

// Retrieve finds the most relevant memories for the current message.
// Combines semantic similarity with importance and recency scoring.
func (r *Retriever) Retrieve(ctx context.Context, conversationID string, currentMessage string, limit int) ([]Memory, error) {
	// Generate query embedding
	queryEmb, err := r.embedder.Embed(ctx, currentMessage)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	// Retrieve candidate memories (get more than needed for reranking)
	candidates, err := r.store.SearchByVector(ctx, conversationID, queryEmb, limit*3)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}

	if len(candidates) == 0 {
		return []Memory{}, nil
	}

	// Re-rank candidates by combined score
	scored := r.scoreMemories(candidates)

	// Return top-k
	if len(scored) > limit {
		scored = scored[:limit]
	}

	// Update access info for retrieved memories (async, best-effort)
	go func() {
		for _, mem := range scored {
			_ = r.store.UpdateAccessInfo(context.Background(), mem.ID)
		}
	}()

	return scored, nil
}

// scoredMemory wraps a Memory with its computed score.
type scoredMemory struct {
	memory Memory
	score  float64
}

// scoreMemories computes a combined score for each memory based on:
// - Semantic similarity (already from vector search)
// - Importance (user-defined or LLM-extracted)
// - Recency (newer memories are preferred)
// - Access frequency (frequently accessed memories are preferred)
func (r *Retriever) scoreMemories(memories []Memory) []Memory {
	now := time.Now()
	scored := make([]scoredMemory, len(memories))

	for i, mem := range memories {
		// Similarity score is implicit from vector search ordering
		// We use the position in results as a proxy (first = most similar)
		similarityScore := 1.0 - float64(i)/float64(len(memories))

		// Importance score (0.0-1.0, directly from memory)
		importanceScore := mem.Importance

		// Recency score: exponential decay with 30-day half-life
		// Recent memories get higher scores
		daysSince := now.Sub(mem.CreatedAt).Hours() / 24.0
		recencyScore := math.Exp(-daysSince / 30.0)

		// Access frequency score: logarithmic (diminishing returns)
		accessScore := math.Log1p(float64(mem.AccessCount)) / 5.0 // normalized to ~0-1
		if accessScore > 1.0 {
			accessScore = 1.0
		}

		// Combined score (weighted average)
		// Similarity and importance are most important
		combined := 0.4*similarityScore +
			0.35*importanceScore +
			0.15*recencyScore +
			0.10*accessScore

		scored[i] = scoredMemory{
			memory: mem,
			score:  combined,
		}
	}

	// Sort by combined score (descending)
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	// Extract memories
	result := make([]Memory, len(scored))
	for i, sm := range scored {
		result[i] = sm.memory
	}

	return result
}

// RetrieveByType retrieves memories of specific types only.
func (r *Retriever) RetrieveByType(ctx context.Context, conversationID string, types []MemoryType, limit int) ([]Memory, error) {
	return r.store.List(ctx, MemoryQuery{
		ConversationID: conversationID,
		Types:          types,
		MinImportance:  0.5,
		Limit:          limit,
	})
}
