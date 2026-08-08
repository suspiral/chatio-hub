package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type manifestDocument struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Source   string `json:"source"`
	URL      string `json:"url"`
}

type apiDocument struct {
	ID        string `json:"id"`
	SourceURL string `json:"source_url"`
	Status    string `json:"status"`
	Error     string `json:"error"`
}

type apiEnvelope[T any] struct {
	Success bool      `json:"success"`
	Data    T         `json:"data"`
	Error   *apiError `json:"error,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type pagedDocuments struct {
	Items    []apiDocument `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type importer struct {
	baseURL string
	token   string
	client  *http.Client
}

func main() {
	dataset := flag.String("dataset", filepath.FromSlash("../data/volcengine_ark"), "dataset directory containing documents.json and raw/")
	baseURL := flag.String("base-url", "http://127.0.0.1:8080", "ChatioHub backend base URL")
	limit := flag.Int("limit", 0, "maximum documents to process; 0 means all")
	dryRun := flag.Bool("dry-run", false, "validate inputs and show work without calling the API")
	retryFailed := flag.Bool("retry-failed", true, "reindex matching documents whose status is failed")
	flag.Parse()

	token := strings.TrimSpace(os.Getenv("ADMIN_TOKEN"))
	if token == "" {
		token = "dev-admin-token"
	}
	if err := run(context.Background(), *dataset, *baseURL, token, *limit, *dryRun, *retryFailed); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, dataset, baseURL, token string, limit int, dryRun, retryFailed bool) error {
	documents, err := loadManifest(filepath.Join(dataset, "documents.json"))
	if err != nil {
		return err
	}
	if limit > 0 && limit < len(documents) {
		documents = documents[:limit]
	}

	imp := &importer{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  &http.Client{Timeout: 5 * time.Minute},
	}
	existing := map[string]apiDocument{}
	if !dryRun {
		existing, err = imp.listDocuments(ctx)
		if err != nil {
			return fmt.Errorf("list existing documents: %w", err)
		}
	}

	var imported, skipped, retried, failed int
	for index, document := range documents {
		content, readErr := os.ReadFile(filepath.Join(dataset, "raw", document.ID+".md"))
		if readErr != nil {
			failed++
			log.Printf("[%d/%d] %s read failed: %v", index+1, len(documents), document.ID, readErr)
			continue
		}
		if strings.TrimSpace(string(content)) == "" {
			failed++
			log.Printf("[%d/%d] %s skipped: empty content", index+1, len(documents), document.ID)
			continue
		}
		if dryRun {
			log.Printf("[%d/%d] would import %s %q (%d bytes)", index+1, len(documents), document.ID, document.Title, len(content))
			continue
		}

		if current, ok := existing[canonicalSourceURL(document.URL)]; ok {
			if retryFailed && current.Status == "failed" {
				updated, reindexErr := imp.reindexDocument(ctx, current.ID)
				if reindexErr != nil || updated.Status != "indexed" {
					failed++
					log.Printf("[%d/%d] %s reindex failed: %v %s", index+1, len(documents), document.ID, reindexErr, updated.Error)
					continue
				}
				retried++
				log.Printf("[%d/%d] reindexed %s %q", index+1, len(documents), document.ID, document.Title)
				continue
			}
			skipped++
			log.Printf("[%d/%d] skipped existing %s %q (%s)", index+1, len(documents), document.ID, document.Title, current.Status)
			continue
		}

		created, createErr := imp.createDocument(ctx, document, string(content))
		if createErr != nil || created.Status != "indexed" {
			failed++
			log.Printf("[%d/%d] %s import failed: %v %s", index+1, len(documents), document.ID, createErr, created.Error)
			continue
		}
		imported++
		existing[canonicalSourceURL(document.URL)] = created
		log.Printf("[%d/%d] imported %s %q", index+1, len(documents), document.ID, document.Title)
	}

	log.Printf("complete total=%d imported=%d retried=%d skipped=%d failed=%d dry_run=%t", len(documents), imported, retried, skipped, failed, dryRun)
	if failed > 0 {
		return fmt.Errorf("%d documents failed", failed)
	}
	return nil
}

func loadManifest(path string) ([]manifestDocument, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var documents []manifestDocument
	if err := json.Unmarshal(content, &documents); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	if len(documents) == 0 {
		return nil, errors.New("document manifest is empty")
	}
	return documents, nil
}

func (i *importer) listDocuments(ctx context.Context) (map[string]apiDocument, error) {
	items := map[string]apiDocument{}
	for page := 1; ; page++ {
		var envelope apiEnvelope[pagedDocuments]
		path := fmt.Sprintf("/api/admin/knowledge/documents?page=%d&page_size=100", page)
		if err := i.request(ctx, http.MethodGet, path, nil, &envelope); err != nil {
			return nil, err
		}
		for _, document := range envelope.Data.Items {
			if document.SourceURL != "" {
				items[canonicalSourceURL(document.SourceURL)] = document
			}
		}
		if len(envelope.Data.Items) == 0 || page*envelope.Data.PageSize >= envelope.Data.Total {
			break
		}
	}
	return items, nil
}

func (i *importer) createDocument(ctx context.Context, document manifestDocument, content string) (apiDocument, error) {
	body := map[string]string{
		"title":       document.Title,
		"content":     content,
		"source_type": "volcengine_ark",
		"source_url":  document.URL,
	}
	var envelope apiEnvelope[apiDocument]
	err := i.request(ctx, http.MethodPost, "/api/admin/knowledge/documents", body, &envelope)
	return envelope.Data, err
}

func (i *importer) reindexDocument(ctx context.Context, id string) (apiDocument, error) {
	var envelope apiEnvelope[apiDocument]
	err := i.request(ctx, http.MethodPost, "/api/admin/knowledge/documents/"+id+"/reindex", nil, &envelope)
	return envelope.Data, err
}

func (i *importer) request(ctx context.Context, method, path string, body any, destination any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, i.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("X-Admin-Token", i.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := i.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("API %s %s returned %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(payload)))
	}
	if err := json.Unmarshal(payload, destination); err != nil {
		return fmt.Errorf("decode API response: %w", err)
	}
	return nil
}

func canonicalSourceURL(value string) string {
	value = strings.TrimSpace(value)
	if before, _, ok := strings.Cut(value, "?"); ok {
		value = before
	}
	return strings.TrimRight(value, "/")
}
