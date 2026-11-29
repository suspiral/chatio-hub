package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/model"
)

type mockKnowledgeDocumentStore struct {
	docs []model.Document
	byID map[string]*model.Document
	err  error
}

func (m *mockKnowledgeDocumentStore) ListDocuments(_ context.Context, _, _ int, status string) ([]model.Document, int, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	var out []model.Document
	for _, d := range m.docs {
		if status == "" || d.Status == status {
			out = append(out, d)
		}
	}
	return out, len(out), nil
}

func (m *mockKnowledgeDocumentStore) GetDocument(_ context.Context, id string) (*model.Document, error) {
	if m.err != nil {
		return nil, m.err
	}
	doc, ok := m.byID[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return doc, nil
}

type mockConversationTitleStore struct {
	conversationID string
	title          string
	updated        bool
	err            error
}

func (m *mockConversationTitleStore) UpdateConversationTitleIfDefault(_ context.Context, conversationID, title string) (bool, error) {
	m.conversationID = conversationID
	m.title = title
	if m.err != nil {
		return false, m.err
	}
	return m.updated, nil
}

func TestKnowledgeListDocumentsTool(t *testing.T) {
	store := &mockKnowledgeDocumentStore{
		docs: []model.Document{
			{ID: "doc-1", Title: "Docker 部署指南", Status: "indexed", ChunkCount: 6},
			{ID: "doc-2", Title: "API 限流与错误码", Status: "indexed", ChunkCount: 4},
			{ID: "doc-3", Title: "索引中文档", Status: "indexing", ChunkCount: 0},
		},
	}
	tool := NewKnowledgeListDocumentsTool(store)

	res, err := tool.Execute(context.Background(), json.RawMessage(`{"keyword":"限流","limit":5}`))
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success, got error: %s", res.Error)
	}
	if !strings.Contains(res.Content, "doc-2") || strings.Contains(res.Content, "doc-1") {
		t.Fatalf("unexpected filtered output: %s", res.Content)
	}
	if got := res.Metadata["document_count"]; got != 1 {
		t.Fatalf("document_count = %v, want 1", got)
	}
}

func TestKnowledgeReadDocumentTool(t *testing.T) {
	longContent := strings.Repeat("甲", maxReadDocumentRunes+50)
	store := &mockKnowledgeDocumentStore{
		byID: map[string]*model.Document{
			"doc-ready":    {ID: "doc-ready", Title: "完整手册", Status: "indexed", Content: longContent},
			"doc-indexing": {ID: "doc-indexing", Title: "未就绪", Status: "indexing", Content: "abc"},
		},
	}
	tool := NewKnowledgeReadDocumentTool(store)

	// 1. 截断读取与 offset 提示
	res, err := tool.Execute(context.Background(), json.RawMessage(`{"document_id":"doc-ready"}`))
	if err != nil || !res.Success {
		t.Fatalf("first read failed: res=%+v err=%v", res, err)
	}
	if res.Metadata["truncated"] != true || !strings.Contains(res.Content, "offset=6000") {
		t.Fatalf("expected truncated output with next offset, got: %+v", res.Metadata)
	}

	// 2. 续读剩余部分
	res2, err := tool.Execute(context.Background(), json.RawMessage(`{"document_id":"doc-ready","offset":6000}`))
	if err != nil || !res2.Success || res2.Metadata["truncated"] != false {
		t.Fatalf("second read failed: res=%+v err=%v", res2, err)
	}

	// 3. 拒绝未就绪文档与非法 offset
	resIndexing, _ := tool.Execute(context.Background(), json.RawMessage(`{"document_id":"doc-indexing"}`))
	if resIndexing.Success {
		t.Fatal("expected non-ready document to fail")
	}
	resNeg, _ := tool.Execute(context.Background(), json.RawMessage(`{"document_id":"doc-ready","offset":-1}`))
	if resNeg.Success {
		t.Fatal("expected negative offset to fail")
	}
}

func TestUpdateConversationTitleTool(t *testing.T) {
	store := &mockConversationTitleStore{updated: true}
	tool := NewUpdateConversationTitleTool(store, "conv-99")

	res, err := tool.Execute(context.Background(), json.RawMessage(`{"title":"  《Docker 部署排查》\n "}`))
	if err != nil || !res.Success {
		t.Fatalf("Execute failed: res=%+v err=%v", res, err)
	}
	if store.conversationID != "conv-99" || store.title != "Docker 部署排查" {
		t.Fatalf("unexpected stored call: id=%q title=%q", store.conversationID, store.title)
	}

	// 标题过短被拒绝
	resShort, _ := tool.Execute(context.Background(), json.RawMessage(`{"title":"a"}`))
	if resShort.Success {
		t.Fatal("expected 1-char title to be rejected")
	}
}

func TestFactoryWithOptionalAgenticStores(t *testing.T) {
	factory := NewFactory(
		&mockHandoffStore{},
		&mockKnowledgeSearcher{},
		WithDocumentStore(&mockKnowledgeDocumentStore{}),
		WithTitleStore(&mockConversationTitleStore{}),
	)
	regs := factory.Build(agent.ToolContext{ConversationID: "conv-1"})
	if len(regs) != 8 {
		t.Fatalf("expected 8 tool registrations, got %d", len(regs))
	}
}
