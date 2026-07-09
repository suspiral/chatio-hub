package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

// Store provides persistence for agent memories with vector search capability.
type Store struct {
	db *pgxpool.Pool
}

// NewStore creates a new memory store.
func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// Save persists a memory to the database.
func (s *Store) Save(ctx context.Context, mem Memory) error {
	embedding := pgvector.NewVector(mem.Embedding)

	_, err := s.db.Exec(ctx, `
		INSERT INTO agent_memories (
			id, conversation_id, memory_type, content, importance,
			access_count, last_accessed_at, embedding, embedding_model,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			content = EXCLUDED.content,
			importance = EXCLUDED.importance,
			embedding = EXCLUDED.embedding,
			updated_at = EXCLUDED.updated_at
	`,
		mem.ID, mem.ConversationID, string(mem.Type), mem.Content, mem.Importance,
		mem.AccessCount, mem.LastAccessedAt, embedding, mem.EmbeddingModel,
		mem.CreatedAt, mem.UpdatedAt,
	)

	return err
}

// SearchByVector retrieves memories semantically similar to the query embedding.
// Results are ordered by cosine similarity (closest first).
func (s *Store) SearchByVector(ctx context.Context, conversationID string, queryEmbedding []float32, limit int) ([]Memory, error) {
	vec := pgvector.NewVector(queryEmbedding)

	rows, err := s.db.Query(ctx, `
		SELECT id, conversation_id, memory_type, content, importance,
		       access_count, last_accessed_at, embedding, embedding_model,
		       created_at, updated_at,
		       1 - (embedding <=> $1) as similarity
		FROM agent_memories
		WHERE conversation_id = $2
		  AND embedding IS NOT NULL
		ORDER BY embedding <=> $1
		LIMIT $3
	`, vec, conversationID, limit)
	if err != nil {
		return nil, fmt.Errorf("query memories: %w", err)
	}
	defer rows.Close()

	var memories []Memory
	for rows.Next() {
		var m Memory
		var embedding pgvector.Vector
		var similarity float64
		var lastAccessed *time.Time

		err := rows.Scan(
			&m.ID, &m.ConversationID, &m.Type, &m.Content, &m.Importance,
			&m.AccessCount, &lastAccessed, &embedding, &m.EmbeddingModel,
			&m.CreatedAt, &m.UpdatedAt, &similarity,
		)
		if err != nil {
			return nil, fmt.Errorf("scan memory: %w", err)
		}

		m.LastAccessedAt = lastAccessed
		m.Embedding = embedding.Slice()
		memories = append(memories, m)
	}

	return memories, rows.Err()
}

// List retrieves memories for a conversation with optional filters.
func (s *Store) List(ctx context.Context, query MemoryQuery) ([]Memory, error) {
	sqlQuery := `
		SELECT id, conversation_id, memory_type, content, importance,
		       access_count, last_accessed_at, embedding, embedding_model,
		       created_at, updated_at
		FROM agent_memories
		WHERE conversation_id = $1
		  AND importance >= $2
	`
	args := []interface{}{query.ConversationID, query.MinImportance}

	if len(query.Types) > 0 {
		sqlQuery += ` AND memory_type = ANY($3)`
		typeStrings := make([]string, len(query.Types))
		for i, t := range query.Types {
			typeStrings[i] = string(t)
		}
		args = append(args, typeStrings)
	}

	sqlQuery += ` ORDER BY importance DESC, created_at DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1)
	args = append(args, query.Limit)

	rows, err := s.db.Query(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query memories: %w", err)
	}
	defer rows.Close()

	var memories []Memory
	for rows.Next() {
		var m Memory
		var embedding pgvector.Vector
		var lastAccessed *time.Time

		err := rows.Scan(
			&m.ID, &m.ConversationID, &m.Type, &m.Content, &m.Importance,
			&m.AccessCount, &lastAccessed, &embedding, &m.EmbeddingModel,
			&m.CreatedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan memory: %w", err)
		}

		m.LastAccessedAt = lastAccessed
		if embedding.Slice() != nil {
			m.Embedding = embedding.Slice()
		}
		memories = append(memories, m)
	}

	return memories, rows.Err()
}

// UpdateAccessInfo increments access count and updates last accessed time.
func (s *Store) UpdateAccessInfo(ctx context.Context, memoryID string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE agent_memories
		SET access_count = access_count + 1,
		    last_accessed_at = now()
		WHERE id = $1
	`, memoryID)
	return err
}

// Delete removes a memory by ID.
func (s *Store) Delete(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM agent_memories WHERE id = $1`, id)
	return err
}

// DeleteByConversation removes all memories for a conversation.
func (s *Store) DeleteByConversation(ctx context.Context, conversationID string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM agent_memories WHERE conversation_id = $1`, conversationID)
	return err
}

// Count returns the number of memories for a conversation.
func (s *Store) Count(ctx context.Context, conversationID string) (int, error) {
	var count int
	err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM agent_memories WHERE conversation_id = $1
	`, conversationID).Scan(&count)
	return count, err
}
