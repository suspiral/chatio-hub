package agent

import (
	"context"
	"encoding/json"
	"testing"
)

// mockTool 用于测试
type mockTool struct {
	name string
}

func (m *mockTool) Name() string            { return m.name }
func (m *mockTool) Description() string     { return "mock" }
func (m *mockTool) Schema() json.RawMessage { return json.RawMessage(`{}`) }
func (m *mockTool) Execute(ctx context.Context, input json.RawMessage) (*ToolResult, error) {
	return &ToolResult{Success: true}, nil
}

func TestRegistryRejectsNilTool(t *testing.T) {
	registry := NewToolRegistry()
	err := registry.Register(ToolRegistration{
		Tool:     nil,
		MaxCalls: 1,
	})
	if err == nil {
		t.Fatal("expected error when registering nil tool")
	}
}

func TestRegistryRejectsDuplicateToolName(t *testing.T) {
	registry := NewToolRegistry()
	tool := &mockTool{name: "test"}

	if err := registry.Register(ToolRegistration{Tool: tool}); err != nil {
		t.Fatalf("first registration should succeed: %v", err)
	}

	err := registry.Register(ToolRegistration{Tool: tool})
	if err == nil {
		t.Fatal("expected error when registering duplicate tool name")
	}
}

func TestRegistryStoresMaxCallsAndForceFinal(t *testing.T) {
	registry := NewToolRegistry()

	if err := registry.Register(ToolRegistration{
		Tool:              &mockTool{name: "search"},
		MaxCalls:          2,
		ForceFinalOnLimit: false,
	}); err != nil {
		t.Fatal(err)
	}

	if err := registry.Register(ToolRegistration{
		Tool:              &mockTool{name: "handoff"},
		MaxCalls:          1,
		ForceFinalOnLimit: true,
	}); err != nil {
		t.Fatal(err)
	}

	if got := registry.GetMaxCalls("search"); got != 2 {
		t.Errorf("search MaxCalls = %d, want 2", got)
	}
	if got := registry.GetMaxCalls("handoff"); got != 1 {
		t.Errorf("handoff MaxCalls = %d, want 1", got)
	}

	if registry.ShouldForceFinal("search") {
		t.Error("search should not force final")
	}
	if !registry.ShouldForceFinal("handoff") {
		t.Error("handoff should force final")
	}
}
