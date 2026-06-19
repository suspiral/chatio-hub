package main

import (
	"context"
	"log"
	"os"

	"chatio-hub/backend/internal/embedding"
	"chatio-hub/backend/internal/repository"
	"chatio-hub/backend/internal/storage"
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://chatio:chatio@localhost:5432/chatio_hub?sslmode=disable"
	}

	jinaKey := os.Getenv("JINA_API_KEY")
	if jinaKey == "" {
		log.Fatal("JINA_API_KEY is required")
	}

	db, err := storage.NewPostgresPool(ctx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer db.Close()

	repos := repository.New(db, "")
	embClient := embedding.NewJinaEmbedding(jinaKey, 768)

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

	log.Printf("generating embeddings for %d faqs...", len(faqs))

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

		if err := repos.UpdateFAQEmbedding(ctx, f.ID, vec, "jina-embeddings-v3", len(vec)); err != nil {
			log.Printf("update embedding failed for faq %s: %v", f.ID, err)
			failCount++
			continue
		}

		successCount++
		log.Printf("generated embedding for faq %s (%d/%d)", f.ID, successCount+failCount, len(faqs))
	}

	log.Printf("done: %d success, %d failed", successCount, failCount)
}
