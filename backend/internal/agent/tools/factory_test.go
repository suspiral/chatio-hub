package tools

import (
	"context"
	"encoding/json"
	"testing"

	"chatio-hub/backend/internal/agent"
	"chatio-hub/backend/internal/model"
)

// mockHandoffStore 用于测试
type mockHandoffStore struct {
	called         bool
	conversationID string
	requestedBy    string
	reason         string
}

func (m *mockHandoffStore) RequestHandoff(ctx context.Context, conversationID, requestedBy, reason string) error {
	m.called = true
	m.conversationID = conversationID
	m.requestedBy = requestedBy
	m.reason = reason
	return nil
}

// mockKnowledgeSearcher 用于测试
type mockKnowledgeSearcher struct {
	queryReceived string
}

func (m *mockKnowledgeSearcher) Retrieve(ctx context.Context, query string, topK int) ([]model.SearchResult, error) {
	m.queryReceived = query
	return []model.SearchResult{
		{Content: "result 1"},
		{Content: "result 2"},
		{Content: "result 3"},
	}, nil
}

func TestFactoryBuildsTools(t *testing.T) {
	store := &mockHandoffStore{}
	searcher := &mockKnowledgeSearcher{}
	factory := NewFactory(store, searcher)

	regs := factory.Build(agent.ToolContext{
		ConversationID: "conv-1",
	})

	if len(regs) != 5 {
		t.Fatalf("expected 5 tool registrations, got %d", len(regs))
	}

	wantTools := map[string]int{
		"request_human_handoff": 1,
		"knowledge_search":      2,
		"get_current_time":      1,
		"calculator":            3,
		"validate_json_syntax":  2,
	}
	for _, reg := range regs {
		wantMaxCalls, ok := wantTools[reg.Tool.Name()]
		if !ok {
			t.Fatalf("unexpected tool %q", reg.Tool.Name())
		}
		if reg.MaxCalls != wantMaxCalls {
			t.Errorf("%s MaxCalls = %d, want %d", reg.Tool.Name(), reg.MaxCalls, wantMaxCalls)
		}
		delete(wantTools, reg.Tool.Name())
	}
	if len(wantTools) != 0 {
		t.Fatalf("missing tools: %v", wantTools)
	}

	// 验证转人工工具配置
	var handoffReg *agent.ToolRegistration
	var searchReg *agent.ToolRegistration

	for i := range regs {
		if regs[i].Tool.Name() == "request_human_handoff" {
			handoffReg = &regs[i]
		} else if regs[i].Tool.Name() == "knowledge_search" {
			searchReg = &regs[i]
		}
	}

	if handoffReg == nil {
		t.Fatal("handoff tool not registered")
	}
	if handoffReg.MaxCalls != 1 {
		t.Errorf("handoff MaxCalls = %d, want 1", handoffReg.MaxCalls)
	}
	if !handoffReg.ForceFinalOnLimit {
		t.Error("handoff should force final on limit")
	}

	if searchReg == nil {
		t.Fatal("search tool not registered")
	}
	if searchReg.MaxCalls != 2 {
		t.Errorf("search MaxCalls = %d, want 2", searchReg.MaxCalls)
	}
	if searchReg.ForceFinalOnLimit {
		t.Error("search should not force final on limit")
	}
}

func TestHandoffToolCallsStore(t *testing.T) {
	store := &mockHandoffStore{}
	tool := NewHandoffTool(store, "conv-123")

	input := json.RawMessage(`{"reason":"用户要求"}`)
	result, err := tool.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !result.Success {
		t.Error("expected success")
	}
	if !store.called {
		t.Error("store.RequestHandoff not called")
	}
	if store.conversationID != "conv-123" {
		t.Errorf("wrong conversation ID: %s", store.conversationID)
	}
	if store.requestedBy != "ai" {
		t.Errorf("requestedBy = %q, want ai", store.requestedBy)
	}
	if store.reason != "用户要求" {
		t.Errorf("reason = %q", store.reason)
	}
}

func TestKnowledgeSearchToolReturnsResultCount(t *testing.T) {
	searcher := &mockKnowledgeSearcher{}
	tool := NewKnowledgeSearchTool(searcher)

	input := json.RawMessage(`{"query":"检索关键词"}`)
	result, err := tool.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !result.Success {
		t.Error("expected success")
	}

	// 验证 result_count 在 Metadata 中
	if result.Metadata == nil {
		t.Fatal("Metadata is nil")
	}
	count, ok := result.Metadata["result_count"]
	if !ok {
		t.Fatal("result_count not in Metadata")
	}
	if count != 3 {
		t.Errorf("result_count = %v, want 3", count)
	}

	// 模型可以在补充调用时传入更精确的检索查询。
	if searcher.queryReceived != "检索关键词" {
		t.Errorf("query = %q, want %q", searcher.queryReceived, "检索关键词")
	}
}
