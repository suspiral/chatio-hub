package agent

import (
	"encoding/json"
	"testing"

	"chatio-hub/backend/internal/model"
)

func TestExcludeMessageByID(t *testing.T) {
	messages := []model.Message{
		{ID: "previous", Content: "上一条"},
		{ID: "current", Content: "当前问题"},
	}

	filtered := excludeMessageByID(messages, "current")
	if len(filtered) != 1 {
		t.Fatalf("expected one historical message, got %d", len(filtered))
	}
	if filtered[0].ID != "previous" {
		t.Fatalf("unexpected message retained: %q", filtered[0].ID)
	}
	if len(messages) != 2 {
		t.Fatal("input slice must not be modified")
	}
}

func TestToolCallSignatureCanonicalizesJSON(t *testing.T) {
	first := toolCallSignature("knowledge_search", json.RawMessage(`{"query":"限流","top_k":5}`))
	second := toolCallSignature("knowledge_search", json.RawMessage(`{ "top_k": 5, "query": "限流" }`))
	if first != second {
		t.Fatalf("expected equivalent JSON arguments to share a signature: %q != %q", first, second)
	}

	different := toolCallSignature("knowledge_search", json.RawMessage(`{"query":"计费","top_k":5}`))
	if first == different {
		t.Fatal("different arguments must not share a signature")
	}
}

func TestContainsInternalToolProtocol(t *testing.T) {
	if !containsInternalToolProtocol(`<｜｜DSML｜｜tool_calls><｜｜DSML｜｜invoke name="knowledge_search">`) {
		t.Fatal("expected DSML tool protocol to be detected")
	}
	if containsInternalToolProtocol("Function Calling 的响应可能包含 tool_calls 字段。") {
		t.Fatal("normal documentation text must not be treated as protocol leakage")
	}
}
