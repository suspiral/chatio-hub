package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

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
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	messages, err := h.widget.ListMessages(c.Request.Context(), c.Param("conversation_id"), c.Query("after_id"), limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{"items": messages, "has_more": false})
}
