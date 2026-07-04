package repository

import (
	"context"
	"fmt"

	"github.com/pgvector/pgvector-go"

	"chatio-hub/backend/internal/model"
)

// scanDocument maps a row to a Document. Passed to QueryRow/Scan.
func scanDocument(row interface{ Scan(...interface{}) error }) (*model.Document, error) {
	var d model.Document
	err := row.Scan(&d.ID, &d.Title, &d.SourceType, &d.SourceURL, &d.Content,
		&d.Status, &d.ChunkCount, &d.Error, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) CreateDocument(ctx context.Context, doc model.Document) (*model.Document, error) {
	if doc.ID == "" {
		doc.ID = NewID()
	}
	if doc.SourceType == "" {
		doc.SourceType = "manual"
	}
	if doc.Status == "" {
		doc.Status = "indexing"
	}
	row := r.db.QueryRow(ctx, `
		INSERT INTO documents (id, title, source_type, source_url, content, status, chunk_count, error)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, source_type, source_url, content, status, chunk_count, error, created_at, updated_at
	`, doc.ID, doc.Title, doc.SourceType, doc.SourceURL, doc.Content, doc.Status, doc.ChunkCount, doc.Error)
	return scanDocument(row)
}

func (r *Repository) GetDocument(ctx context.Context, id string) (*model.Document, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, title, source_type, source_url, content, status, chunk_count, error, created_at, updated_at
		FROM documents WHERE id = $1
	`, id)
	return scanDocument(row)
}

func (r *Repository) ListDocuments(ctx context.Context, page int, pageSize int, status string) ([]model.Document, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var (
		total int
		args  []interface{}
		where = "WHERE deleted_at IS NULL"
	)
	// documents has no deleted_at; status filter only.
	if status != "" {
		args = append(args, status)
		where = fmt.Sprintf("WHERE status = $%d", len(args))
	}

	countArgs := args
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM documents "+where, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, pageSize, offset)
	rows, err := r.db.Query(ctx, `
		SELECT id, title, source_type, source_url, content, status, chunk_count, error, created_at, updated_at
		FROM documents `+where+`
		ORDER BY created_at DESC
		LIMIT $`+fmt.Sprintf("%d", len(args)-1)+` OFFSET $`+fmt.Sprintf("%d", len(args))+`
	`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []model.Document
	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *d)
	}
	return items, total, rows.Err()
}

// UpdateDocumentStatus records the outcome of indexing: chunk_count on success,
// an error message on failure.
func (r *Repository) UpdateDocumentStatus(ctx context.Context, id string, status string, chunkCount int, errMsg string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE documents
		SET status = $2, chunk_count = $3, error = $4, updated_at = now()
		WHERE id = $1
	`, id, status, chunkCount, errMsg)
	return err
}

// DeleteDocument removes a document and its chunks (CASCADE handles chunks).
func (r *Repository) DeleteDocument(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM documents WHERE id = $1`, id)
	return err
}

// DeleteChunksByDocument clears chunks for a document so it can be re-indexed.
func (r *Repository) DeleteChunksByDocument(ctx context.Context, documentID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM knowledge_chunks WHERE document_id = $1`, documentID)
	return err
}

// CreateKnowledgeChunks inserts chunks and their per-chunk embeddings in one
// transaction so a partial failure doesn't leave half a document indexed. Each
// chunk gets its own embedding (parallel array).
func (r *Repository) CreateKnowledgeChunks(ctx context.Context, chunks []model.KnowledgeChunk, embeddings [][]float32, modelName string, dimensions int) error {
	if len(chunks) == 0 {
		return nil
	}
	if len(embeddings) != len(chunks) {
		return fmt.Errorf("embeddings count %d does not match chunks count %d", len(embeddings), len(chunks))
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin chunk tx: %w", err)
	}
	defer tx.Rollback(ctx)

	for i, c := range chunks {
		if c.ID == "" {
			c.ID = NewID()
		}
		vec := pgvector.NewVector(embeddings[i])
		_, err := tx.Exec(ctx, `
			INSERT INTO knowledge_chunks (id, document_id, content, chunk_index, token_count, embedding, embedding_model, embedding_dimensions)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, c.ID, c.DocumentID, c.Content, c.ChunkIndex, c.TokenCount, vec, modelName, dimensions)
		if err != nil {
			return fmt.Errorf("insert chunk %d: %w", c.ChunkIndex, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit chunk tx: %w", err)
	}
	return nil
}

// SearchKnowledgeByVector returns chunks whose embedding is within `threshold`
// cosine distance of the query, closest first. Score is 1 - distance (clamped
// to 0), so a perfect match is 1.0. Joins documents for the title so callers
// can cite the source.
func (r *Repository) SearchKnowledgeByVector(ctx context.Context, queryVec []float32, limit int, threshold float64) ([]model.SearchResult, error) {
	if limit <= 0 {
		limit = 5
	}
	vec := pgvector.NewVector(queryVec)
	rows, err := r.db.Query(ctx, `
		SELECT c.document_id, d.title, c.chunk_index, c.content,
		       (1.0 - (c.embedding <=> $1)) AS score
		FROM knowledge_chunks c
		JOIN documents d ON d.id = c.document_id
		WHERE c.embedding IS NOT NULL
			AND d.status = 'indexed'
			AND (c.embedding <=> $1) <= $2
		ORDER BY c.embedding <=> $1
		LIMIT $3
	`, vec, threshold, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.SearchResult
	for rows.Next() {
		var r model.SearchResult
		if err := rows.Scan(&r.DocumentID, &r.DocumentTitle, &r.ChunkIndex, &r.Content, &r.Score); err != nil {
			return nil, err
		}
		if r.Score < 0 {
			r.Score = 0
		}
		r.Source = "vector"
		results = append(results, r)
	}
	return results, rows.Err()
}

// SearchKnowledgeByKeyword returns chunks whose content matches the query via
// ILIKE. Score is a fixed rank-derived value assigned by the caller during RRF
// fusion; here we return 0 and let the retriever rank by position.
func (r *Repository) SearchKnowledgeByKeyword(ctx context.Context, query string, limit int) ([]model.SearchResult, error) {
	if limit <= 0 {
		limit = 5
	}
	like := "%" + query + "%"
	rows, err := r.db.Query(ctx, `
		SELECT c.document_id, d.title, c.chunk_index, c.content
		FROM knowledge_chunks c
		JOIN documents d ON d.id = c.document_id
		WHERE d.status = 'indexed'
			AND c.content ILIKE $1
		ORDER BY c.chunk_index
		LIMIT $2
	`, like, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.SearchResult
	for rows.Next() {
		var r model.SearchResult
		if err := rows.Scan(&r.DocumentID, &r.DocumentTitle, &r.ChunkIndex, &r.Content); err != nil {
			return nil, err
		}
		r.Source = "keyword"
		results = append(results, r)
	}
	return results, rows.Err()
}

// ListChunksByDocument returns the chunks of a document in order, for the admin
// UI to show how a document was split. Embeddings are not selected.
func (r *Repository) ListChunksByDocument(ctx context.Context, documentID string) ([]model.KnowledgeChunk, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, document_id, content, chunk_index, token_count, created_at
		FROM knowledge_chunks
		WHERE document_id = $1
		ORDER BY chunk_index
	`, documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.KnowledgeChunk
	for rows.Next() {
		var c model.KnowledgeChunk
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.Content, &c.ChunkIndex, &c.TokenCount, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}
