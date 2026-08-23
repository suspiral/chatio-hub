package repository

import (
	"context"
	"fmt"
	"strings"
	"unicode"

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
		where = ""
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
		headingPath := c.HeadingPath
		if headingPath == nil {
			headingPath = []string{}
		}
		vec := pgvector.NewVector(embeddings[i])
		_, err := tx.Exec(ctx, `
			INSERT INTO knowledge_chunks (id, document_id, content, heading_path, chunk_index, token_count, embedding, embedding_model, embedding_dimensions)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, c.ID, c.DocumentID, c.Content, headingPath, c.ChunkIndex, c.TokenCount, vec, modelName, dimensions)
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
		SELECT c.document_id, d.title, c.heading_path, c.chunk_index, c.content,
		       (1.0 - (c.embedding <=> $1)) AS score
		FROM knowledge_chunks c
		JOIN documents d ON d.id = c.document_id
		WHERE c.embedding IS NOT NULL
			AND d.status IN ('indexed', 'failed')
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
		if err := rows.Scan(&r.DocumentID, &r.DocumentTitle, &r.HeadingPath, &r.ChunkIndex, &r.Content, &r.Score); err != nil {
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

// SearchKnowledgeByKeyword performs a lightweight lexical search suitable for
// mixed Chinese and API-name queries. Titles and heading paths are weighted
// above body text so exact documents such as CreateEndpoint, 错误码 and 模型价格
// rank ahead of chunks that only mention those words in passing.
func (r *Repository) SearchKnowledgeByKeyword(ctx context.Context, query string, limit int) ([]model.SearchResult, error) {
	if limit <= 0 {
		limit = 5
	}
	terms := keywordSearchTerms(query)
	if len(terms) == 0 {
		return []model.SearchResult{}, nil
	}
	rows, err := r.db.Query(ctx, `
		WITH terms AS (
			SELECT DISTINCT term
			FROM unnest($1::text[]) AS term
			WHERE char_length(term) >= 2
		), ranked AS (
			SELECT c.document_id, d.title, c.heading_path, c.chunk_index, c.content,
				SUM((
					CASE WHEN d.title ILIKE '%' || t.term || '%' THEN 12 ELSE 0 END +
					CASE WHEN array_to_string(c.heading_path, ' ') ILIKE '%' || t.term || '%' THEN 6 ELSE 0 END +
					CASE WHEN c.content ILIKE '%' || t.term || '%' THEN 1 ELSE 0 END
				) * LEAST(char_length(t.term), 4))::float8 AS lexical_score
			FROM knowledge_chunks c
			JOIN documents d ON d.id = c.document_id
			CROSS JOIN terms t
			WHERE d.status IN ('indexed', 'failed')
			GROUP BY c.document_id, d.title, c.heading_path, c.chunk_index, c.content
		)
		SELECT document_id, title, heading_path, chunk_index, content, lexical_score
		FROM ranked
		WHERE lexical_score > 0
		ORDER BY lexical_score DESC, title ASC, chunk_index ASC
		LIMIT $2
	`, terms, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.SearchResult
	for rows.Next() {
		var r model.SearchResult
		if err := rows.Scan(&r.DocumentID, &r.DocumentTitle, &r.HeadingPath, &r.ChunkIndex, &r.Content, &r.Score); err != nil {
			return nil, err
		}
		r.Source = "keyword"
		results = append(results, r)
	}
	return results, rows.Err()
}

const maxKeywordSearchTerms = 64

// keywordSearchTerms preserves exact ASCII/API identifiers and expands Han
// text into overlapping 2-4 character n-grams. This avoids requiring an
// external Chinese tokenizer while still matching phrases such as 导入文档、
// 推理接入点 and 触发限流 inside a natural-language question.
func keywordSearchTerms(query string) []string {
	type textRun struct {
		han   bool
		runes []rune
	}

	var runs []textRun
	var current []rune
	currentHan := false
	flush := func() {
		if len(current) == 0 {
			return
		}
		runs = append(runs, textRun{han: currentHan, runes: append([]rune(nil), current...)})
		current = current[:0]
	}

	for _, char := range []rune(strings.ToLower(strings.TrimSpace(query))) {
		isHan := unicode.Is(unicode.Han, char)
		isWord := isHan || unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' || char == '-'
		if !isWord {
			flush()
			continue
		}
		if len(current) > 0 && isHan != currentHan {
			flush()
		}
		currentHan = isHan
		current = append(current, char)
	}
	flush()

	terms := make([]string, 0, maxKeywordSearchTerms)
	seen := make(map[string]struct{}, maxKeywordSearchTerms)
	add := func(value string) bool {
		value = strings.TrimSpace(value)
		if len([]rune(value)) < 2 {
			return true
		}
		if _, ignored := keywordStopTerms[value]; ignored {
			return true
		}
		if _, exists := seen[value]; exists {
			return true
		}
		seen[value] = struct{}{}
		terms = append(terms, value)
		return len(terms) < maxKeywordSearchTerms
	}

	for _, run := range runs {
		if !run.han {
			if !add(string(run.runes)) {
				break
			}
			continue
		}
		for size := 4; size >= 2; size-- {
			if len(run.runes) < size {
				continue
			}
			for start := 0; start+size <= len(run.runes); start++ {
				if !add(string(run.runes[start : start+size])) {
					return terms
				}
			}
		}
	}
	return terms
}

// Product names and conversational filler occur across a large portion of the
// Ark corpus. Letting their n-grams receive title weight promotes announcements
// and legal documents over the actual intent terms (计费、限流、MCP, etc.).
var keywordStopTerms = map[string]struct{}{
	"火山": {}, "山方": {}, "方舟": {}, "火山方": {}, "山方舟": {}, "火山方舟": {},
	"豆包": {}, "包大": {}, "大模": {}, "模型": {}, "豆包大": {}, "包大模": {}, "大模型": {},
	"豆包大模": {}, "包大模型": {},
	"怎么": {}, "如何": {}, "什么": {}, "哪些": {}, "是否": {}, "应该": {}, "调用": {},
	"使用": {}, "支持": {}, "服务": {}, "进行": {}, "返回": {}, "时候": {}, "一个": {}, "这个": {},
}

// ListChunksByDocument returns the chunks of a document in order, for the admin
// UI to show how a document was split. Embeddings are not selected.
func (r *Repository) ListChunksByDocument(ctx context.Context, documentID string) ([]model.KnowledgeChunk, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, document_id, content, heading_path, chunk_index, token_count, created_at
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
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.Content, &c.HeadingPath, &c.ChunkIndex, &c.TokenCount, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

// ReplaceDocumentChunks atomically deletes old chunks and inserts new ones in a transaction.
// This ensures the document remains searchable during reindexing: if embedding fails, old
// chunks stay; if the INSERT fails, neither old nor new chunks exist (rolled back).
func (r *Repository) ReplaceDocumentChunks(ctx context.Context, documentID string, chunks []model.KnowledgeChunk, embeddings [][]float32, modelName string, dimensions int) error {
	if len(chunks) != len(embeddings) {
		return fmt.Errorf("chunks count %d != embeddings count %d", len(chunks), len(embeddings))
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Step 1: Delete old chunks
	if _, err := tx.Exec(ctx, "DELETE FROM knowledge_chunks WHERE document_id = $1", documentID); err != nil {
		return fmt.Errorf("delete old chunks: %w", err)
	}

	// Step 2: Insert new chunks
	for i := range chunks {
		if chunks[i].ID == "" {
			chunks[i].ID = NewID()
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO knowledge_chunks (id, document_id, content, heading_path, chunk_index, token_count, embedding, embedding_model, embedding_dimensions)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, chunks[i].ID, chunks[i].DocumentID, chunks[i].Content, chunks[i].HeadingPath, chunks[i].ChunkIndex, chunks[i].TokenCount, pgvector.NewVector(embeddings[i]), modelName, dimensions)
		if err != nil {
			return fmt.Errorf("insert chunk %d: %w", i, err)
		}
	}

	// Step 3: Publish the new index state in the same transaction. Retrieval
	// therefore sees either the previous complete version or this complete one.
	if _, err := tx.Exec(ctx, `
		UPDATE documents
		SET status = 'indexed', chunk_count = $2, error = '', updated_at = now()
		WHERE id = $1
	`, documentID, len(chunks)); err != nil {
		return fmt.Errorf("update document index status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
