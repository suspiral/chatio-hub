package agent

import (
	"encoding/json"
	"errors"
	"testing"
)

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

func TestResolveToolStatus(t *testing.T) {
	tests := []struct {
		name    string
		current string
		result  *ToolResult
		err     error
		want    string
	}{
		{name: "success", current: "success", result: &ToolResult{Success: true}, want: "success"},
		{name: "tool result failure", current: "success", result: &ToolResult{Success: false}, want: "error"},
		{name: "tool result error text", current: "success", result: &ToolResult{Success: true, Error: "failed"}, want: "error"},
		{name: "execution error", current: "success", result: &ToolResult{Success: true}, err: errors.New("failed"), want: "error"},
		{name: "nil result", current: "success", want: "error"},
		{name: "skipped remains skipped", current: "skipped", result: &ToolResult{Success: false}, want: "skipped"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveToolStatus(tt.current, tt.result, tt.err); got != tt.want {
				t.Fatalf("resolveToolStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}
