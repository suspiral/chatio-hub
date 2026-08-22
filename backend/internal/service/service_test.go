package service

import (
	"strings"
	"testing"

	"chatio-hub/backend/internal/model"
)

// TestIsValidConversationStatus covers the conversation status whitelist used by
// AdminService.UpdateConversationStatus. Pure function, no DB.
func TestIsValidConversationStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"open is valid", model.ConversationStatusOpen, true},
		{"needs_human is valid", model.ConversationStatusNeedsHuman, true},
		{"human_active is valid", model.ConversationStatusHumanActive, true},
		{"closed is valid", model.ConversationStatusClosed, true},
		{"pending is rejected (not admin-settable)", model.ConversationStatusPending, false},
		{"empty is rejected", "", false},
		{"garbage is rejected", "invalid_status", false},
		{"case sensitive", "OPEN", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidConversationStatus(tt.status); got != tt.want {
				t.Errorf("isValidConversationStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

// TestValidateMessageContent covers the admin message content rules: empty and
// whitespace-only rejected, length cap enforced, valid content accepted. Pure
// function, no DB.
func TestValidateMessageContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{"empty rejected", "", true},
		{"whitespace only rejected", "   ", true},
		{"newline only rejected", "\n\t ", true},
		{"short message accepted", "Hello", false},
		{"max length accepted", strings.Repeat("a", 2000), false},
		{"over max rejected", strings.Repeat("a", 2001), true},
		{"leading/trailing spaces accepted after trim", "  hi  ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMessageContent(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateMessageContent(%q) err = %v, wantErr = %v", tt.content, err, tt.wantErr)
			}
		})
	}
}

// TestValidateMessageContent_LengthBoundary confirms the exact boundary at 2000.
func TestValidateMessageContent_LengthBoundary(t *testing.T) {
	if err := validateMessageContent(strings.Repeat("a", 2000)); err != nil {
		t.Errorf("2000 chars should be accepted, got %v", err)
	}
	if err := validateMessageContent(strings.Repeat("a", 2001)); err == nil {
		t.Error("2001 chars should be rejected")
	}
}

// TestIsValidTicketStatus covers the ticket status whitelist used by
// AdminService.UpdateTicketStatus. Pure function, no DB.
func TestIsValidTicketStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"open is valid", model.TicketStatusOpen, true},
		{"in_progress is valid", model.TicketStatusInProgress, true},
		{"resolved is valid", model.TicketStatusResolved, true},
		{"closed is valid", model.TicketStatusClosed, true},
		{"empty is rejected", "", false},
		{"garbage is rejected", "invalid_status", false},
		{"case sensitive", "OPEN", false},
		{"conversation-only status not valid for ticket", model.ConversationStatusPending, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidTicketStatus(tt.status); got != tt.want {
				t.Errorf("isValidTicketStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

// machine: human_active preserves status and skips AI; any other status flips
// to pending and enqueues AI. Pure function, no DB.
func TestComputeVisitorMessageTransition(t *testing.T) {
	tests := []struct {
		name          string
		current       string
		wantTarget    string
		wantEnqueueAI bool
	}{
		{
			name:          "human_active preserves status and skips AI",
			current:       model.ConversationStatusHumanActive,
			wantTarget:    model.ConversationStatusHumanActive,
			wantEnqueueAI: false,
		},
		{
			name:          "open becomes pending and enqueues AI",
			current:       model.ConversationStatusOpen,
			wantTarget:    model.ConversationStatusPending,
			wantEnqueueAI: true,
		},
		{
			name:          "pending stays pending and enqueues AI",
			current:       model.ConversationStatusPending,
			wantTarget:    model.ConversationStatusPending,
			wantEnqueueAI: true,
		},
		{
			name:          "needs_human becomes pending and enqueues AI",
			current:       model.ConversationStatusNeedsHuman,
			wantTarget:    model.ConversationStatusPending,
			wantEnqueueAI: true,
		},
		// Note: closed conversations are rejected earlier in CreateMessage before
		// this function is reached, so it is intentionally not tested here.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target, enqueue := computeVisitorMessageTransition(tt.current)
			if target != tt.wantTarget {
				t.Errorf("target status = %q, want %q", target, tt.wantTarget)
			}
			if enqueue != tt.wantEnqueueAI {
				t.Errorf("shouldEnqueueAI = %v, want %v", enqueue, tt.wantEnqueueAI)
			}
		})
	}
}

// NOTE: Integration tests for WidgetService.ListMessages ownership validation:
//
// These scenarios require database setup and are candidates for E2E or integration tests:
//
// 1. Valid visitor can read their own conversation messages
// 2. Different visitor cannot read another visitor's conversation
// 3. Missing visitor_id is rejected with 400/403
// 4. Invalid site_key is rejected
// 5. Non-existent conversation returns 404
// 6. Empty visitor_id is rejected even if conversation exists
//
// To implement:
// - Create test database with seed data (conversations, messages)
// - Initialize WidgetService with real repository
// - Call ListMessages with valid/invalid parameters
// - Assert error types and empty results for forbidden access
