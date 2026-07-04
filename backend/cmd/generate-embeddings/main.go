package main

import (
	"context"
	"log"

	"chatio-hub/backend/internal/config"
	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/storage"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()

	dsn := cfg.PostgresDSN
	if dsn == "" {
		dsn = "postgres://chatio:chatio@localhost:5432/chatio_hub?sslmode=disable"
	}

	db, err := storage.NewPostgresPool(ctx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer db.Close()

	// Uses the same provider/dimension config as the running server so FAQ
	// embeddings stay consistent with the knowledge_chunks index.
	embClient, err := embedding.NewFromConfig(cfg.Embedding)
	if err != nil {
		log.Fatalf("init embedder: %v", err)
	}
	if embClient == nil {
		log.Fatal("embedding not configured (set EMBEDDING_API_KEY / EMBEDDING_PROVIDER)")
	}

	repos := repository.New(db, "")

	rows, err := db.Query(ctx, `
		SELECT id, question, answer
		FROM faqs
		WHERE embedding IS NULL
			AND deleted_at IS NULL
		ORDER BY created_at ASC
	`)
	if err != nil {
		log.Fatalf("query faqs: %v", err)
	}
	defer rows.Close()

	type faq struct {
		ID       string
		Question string
		Answer   string
	}

	var faqs []faq
	for rows.Next() {
		var f faq
		if err := rows.Scan(&f.ID, &f.Question, &f.Answer); err != nil {
			log.Printf("scan faq: %v", err)
			continue
		}
		faqs = append(faqs, f)
	}

	if len(faqs) == 0 {
		log.Println("no faqs need embedding generation")
		return
	}

	log.Printf("generating embeddings for %d faqs (model=%s dim=%d)...",
		len(faqs), embClient.ModelName(), embClient.Dimensions())

	successCount := 0
	failCount := 0

	for _, f := range faqs {
		text := f.Question + " " + f.Answer
		vec, err := embClient.Embed(ctx, text)
		if err != nil {
			log.Printf("generate embedding failed for faq %s: %v", f.ID, err)
			failCount++
			continue
		}

		if err := repos.UpdateFAQEmbedding(ctx, f.ID, vec, embClient.ModelName(), embClient.Dimensions()); err != nil {
			log.Printf("update embedding failed for faq %s: %v", f.ID, err)
			failCount++
			continue
		}

		successCount++
		log.Printf("generated embedding for faq %s (%d/%d)", f.ID, successCount+failCount, len(faqs))
	}

	log.Printf("done: %d success, %d failed", successCount, failCount)
}
