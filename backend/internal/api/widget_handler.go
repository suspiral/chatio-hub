package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/service"
)

type WidgetHandler struct {
	widget *service.WidgetService
}

func NewWidgetHandler(widget *service.WidgetService) *WidgetHandler {
	return &WidgetHandler{widget: widget}
}

func (h *WidgetHandler) GetConfig(c *gin.Context) {
	settings, err := h.widget.GetConfig(c.Request.Context(), c.Query("site_key"))
	if err != nil {
		respondError(c, http.StatusNotFound, "NOT_FOUND", "widget settings not found")
		return
	}
	respondOK(c, settings)
}

type createConversationRequest struct {
	SiteKey   string         `json:"site_key"`
	VisitorID string         `json:"visitor_id"`
	Metadata  map[string]any `json:"metadata"`
}

func (h *WidgetHandler) CreateConversation(c *gin.Context) {
	var req createConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	pageURL := ""
	if req.Metadata != nil {
		if raw, ok := req.Metadata["page_url"].(string); ok {
			pageURL = raw
		}
	}
	conversation, err := h.widget.CreateConversation(c.Request.Context(), service.CreateConversationInput{
		SiteKey:   req.SiteKey,
		VisitorID: req.VisitorID,
		PageURL:   pageURL,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, conversation)
}

type createMessageRequest struct {
	SiteKey         string `json:"site_key"`
	ConversationID  string `json:"conversation_id"`
	VisitorID       string `json:"visitor_id"`
	ClientMessageID string `json:"client_message_id"`
	Content         string `json:"content"`
}

func (h *WidgetHandler) CreateMessage(c *gin.Context) {
	var req createMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	message, err := h.widget.CreateMessage(c.Request.Context(), service.CreateMessageInput{
		SiteKey:         req.SiteKey,
		ConversationID:  req.ConversationID,
		VisitorID:       req.VisitorID,
		ClientMessageID: req.ClientMessageID,
		Content:         req.Content,
	})
	if err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{
		"message_id":      message.ID,
		"conversation_id": message.ConversationID,
		"status":          "queued",
	})
}

func (h *WidgetHandler) ListMessages(c *gin.Context) {
	siteKey := c.Query("site_key")
	visitorID := c.Query("visitor_id")
	conversationID := c.Param("conversation_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	if siteKey == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "site_key is required")
		return
	}
	if visitorID == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "visitor_id is required")
		return
	}

	afterID := c.Query("after_id")
	beforeID := c.Query("before_id")
	messages, hasMore, err := h.widget.ListMessages(c.Request.Context(), siteKey, visitorID, conversationID, afterID, beforeID, limit)
	if err != nil {
		respondError(c, http.StatusForbidden, "FORBIDDEN", err.Error())
		return
	}

	// Sanitize messages for widget consumption
	publicMessages := sanitizeMessagesForWidget(messages)

	var nextCursor string
	if hasMore && len(messages) > 0 {
		if afterID != "" {
			nextCursor = messages[len(messages)-1].ID
		} else {
			nextCursor = messages[0].ID
		}
	}

	respondOK(c, gin.H{
		"items":       publicMessages,
		"has_more":    hasMore,
		"next_cursor": nextCursor,
	})
}

// WidgetMessageDTO is the sanitized message structure for widget consumption
type WidgetMessageDTO struct {
	ID              string                       `json:"id"`
	ConversationID  string                       `json:"conversation_id"`
	SenderType      string                       `json:"sender_type"`
	Content         string                       `json:"content"`
	Status          string                       `json:"status"`
	CreatedAt       string                       `json:"created_at"`
	UpdatedAt       string                       `json:"updated_at"`
	ProcessingTrace *model.PublicProcessingTrace `json:"processing_trace,omitempty"`
}

func sanitizeMessagesForWidget(messages []model.Message) []WidgetMessageDTO {
	result := make([]WidgetMessageDTO, len(messages))
	for i, msg := range messages {
		result[i] = WidgetMessageDTO{
			ID:              msg.ID,
			ConversationID:  msg.ConversationID,
			SenderType:      msg.SenderType,
			Content:         msg.Content,
			Status:          msg.Status,
			CreatedAt:       msg.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:       msg.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ProcessingTrace: service.SanitizeTrace(msg.ReasoningTrace),
		}
	}
	return result
}
