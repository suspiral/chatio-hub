package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"chatio-hub/backend/internal/ai"
	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/service"
)

type AdminHandler struct {
	admin *service.AdminService
}

func NewAdminHandler(admin *service.AdminService) *AdminHandler {
	return &AdminHandler{admin: admin}
}

func (h *AdminHandler) ListConversations(c *gin.Context) {
	page, pageSize := pagination(c)
	items, total, err := h.admin.ListConversations(c.Request.Context(), page, pageSize, c.Query("status"), c.Query("keyword"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, paged(items, total, page, pageSize))
}

func (h *AdminHandler) ListConversationMessages(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	items, hasMore, err := h.admin.ListMessages(c.Request.Context(), c.Param("conversation_id"), c.Query("before_id"), limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	nextCursor := ""
	if hasMore && len(items) > 0 {
		nextCursor = items[0].ID
	}
	respondOK(c, gin.H{
		"items":       items,
		"has_more":    hasMore,
		"next_cursor": nextCursor,
	})
}

type updateConversationRequest struct {
	Status string `json:"status"`
}

func (h *AdminHandler) UpdateConversation(c *gin.Context) {
	var req updateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	item, err := h.admin.UpdateConversationStatus(c.Request.Context(), c.Param("conversation_id"), req.Status)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "invalid status") {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", errMsg)
		} else if strings.Contains(errMsg, "not found") {
			respondError(c, http.StatusNotFound, "NOT_FOUND", "conversation not found")
		} else {
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", errMsg)
		}
		return
	}
	respondOK(c, item)
}

func (h *AdminHandler) AcceptHandoff(c *gin.Context) {
	var req struct {
		AgentID string `json:"agent_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	if req.AgentID == "" {
		req.AgentID = "admin"
	}

	if err := h.admin.AcceptHandoff(c.Request.Context(), c.Param("conversation_id"), req.AgentID); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	respondOK(c, gin.H{"accepted": true})
}

func (h *AdminHandler) GetWidgetSettings(c *gin.Context) {
	item, err := h.admin.GetWidgetSettings(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, item)
}

func (h *AdminHandler) UpdateWidgetSettings(c *gin.Context) {
	var req model.WidgetSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	item, err := h.admin.UpdateWidgetSettings(c.Request.Context(), req)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, item)
}

func (h *AdminHandler) GetAIProviderSettings(c *gin.Context) {
	items, err := h.admin.ListAIProviderSettings(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	result := make([]gin.H, len(items))
	for i, item := range items {
		result[i] = gin.H{
			"id":              item.ID,
			"name":            item.Name,
			"provider_type":   item.ProviderType,
			"base_url":        item.BaseURL,
			"model":           item.Model,
			"timeout_seconds": item.TimeoutSeconds,
			"enabled":         item.Enabled,
			"is_default":      item.IsDefault,
			"has_api_key":     item.APIKey != "",
			"created_at":      item.CreatedAt,
			"updated_at":      item.UpdatedAt,
		}
	}
	respondOK(c, result)
}

func (h *AdminHandler) UpdateAIProviderSettings(c *gin.Context) {
	var req struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		ProviderType   string `json:"provider_type"`
		BaseURL        string `json:"base_url"`
		Model          string `json:"model"`
		APIKey         string `json:"api_key"`
		TimeoutSeconds int    `json:"timeout_seconds"`
		Enabled        bool   `json:"enabled"`
		IsDefault      bool   `json:"is_default"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	// Validate required fields
	if strings.TrimSpace(req.Name) == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "name is required")
		return
	}
	if strings.TrimSpace(req.ProviderType) == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "provider_type is required")
		return
	}
	if strings.TrimSpace(req.Model) == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "model is required")
		return
	}

	// Validate provider_type
	validTypes := []string{"mock", "openai_compatible", "anthropic", "gemini"}
	validType := false
	for _, t := range validTypes {
		if req.ProviderType == t {
			validType = true
			break
		}
	}
	if !validType {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid provider_type: must be one of mock, openai_compatible, anthropic, gemini")
		return
	}

	// Validate timeout
	if req.TimeoutSeconds <= 0 {
		req.TimeoutSeconds = 30
	}

	settings := model.AIProviderSettings{
		ID:             req.ID,
		Name:           req.Name,
		ProviderType:   req.ProviderType,
		BaseURL:        req.BaseURL,
		Model:          req.Model,
		APIKey:         strings.TrimSpace(req.APIKey),
		TimeoutSeconds: req.TimeoutSeconds,
		Enabled:        req.Enabled,
		IsDefault:      req.IsDefault,
	}

	updated, err := h.admin.UpdateAIProviderSettings(c.Request.Context(), settings)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	respondOK(c, gin.H{
		"id":              updated.ID,
		"name":            updated.Name,
		"provider_type":   updated.ProviderType,
		"base_url":        updated.BaseURL,
		"model":           updated.Model,
		"timeout_seconds": updated.TimeoutSeconds,
		"enabled":         updated.Enabled,
		"has_api_key":     updated.APIKey != "",
		"created_at":      updated.CreatedAt,
		"updated_at":      updated.UpdatedAt,
	})
}

func (h *AdminHandler) DeleteAIProviderSettings(c *gin.Context) {
	id := c.Param("id")
	if err := h.admin.DeleteAIProviderSettings(c.Request.Context(), id); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{"deleted": true})
}

func (h *AdminHandler) TestAIProvider(c *gin.Context) {
	var req struct {
		ID           string `json:"id"`
		ProviderType string `json:"provider_type"`
		BaseURL      string `json:"base_url"`
		Model        string `json:"model"`
		APIKey       string `json:"api_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	apiKey := strings.TrimSpace(req.APIKey)
	// If no new key provided and has ID, use existing key
	if apiKey == "" {
		if req.ID == "" {
			respondError(c, http.StatusBadRequest, "MISSING_API_KEY", "api_key is required for new provider")
			return
		}
		providers, err := h.admin.ListAIProviderSettings(c.Request.Context())
		if err == nil {
			for _, p := range providers {
				if p.ID == req.ID {
					apiKey = p.APIKey
					break
				}
			}
		}
		if apiKey == "" {
			respondError(c, http.StatusBadRequest, "MISSING_API_KEY", "no saved api_key found")
			return
		}
	}

	settings := model.AIProviderSettings{
		ProviderType:   req.ProviderType,
		BaseURL:        req.BaseURL,
		Model:          req.Model,
		APIKey:         apiKey,
		TimeoutSeconds: 10,
	}

	start := time.Now()
	aiRouter := ai.NewRouter()
	result, err := aiRouter.GenerateReply(c.Request.Context(), ai.GenerateReplyRequest{
		ProviderSettings: settings,
		CurrentMessage:   "Hello",
		History:          []ai.Message{},
	})
	latencyMs := time.Since(start).Milliseconds()

	if err != nil {
		respondError(c, http.StatusBadRequest, "TEST_FAILED", err.Error())
		return
	}

	respondOK(c, gin.H{
		"success":      true,
		"message":      fmt.Sprintf("Test successful (%dms)", latencyMs),
		"test_message": result.Content,
	})
}

type sendMessageRequest struct {
	Content string `json:"content"`
}

func (h *AdminHandler) SendMessage(c *gin.Context) {
	conversationID := c.Param("conversation_id")
	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	msg, err := h.admin.CreateAdminMessage(c.Request.Context(), conversationID, req.Content)
	if err != nil {
		errMsg := err.Error()
		if errMsg == "content cannot be empty" || errMsg == "content must be 2000 characters or less" {
			respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", errMsg)
		} else if errMsg == "conversation not found" || strings.Contains(errMsg, "conversation not found") {
			respondError(c, http.StatusNotFound, "NOT_FOUND", "conversation not found")
		} else {
			respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", errMsg)
		}
		return
	}

	respondOK(c, msg)
}

// SearchKnowledge provides a playground API for testing RAG retrieval.
// Returns top-k results with document title, chunk text, heading path, score, and match type.
func (h *AdminHandler) SearchKnowledge(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if query == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "query is required")
		return
	}

	topK, _ := strconv.Atoi(c.DefaultQuery("top_k", "5"))
	if topK < 1 || topK > 20 {
		topK = 5
	}

	start := time.Now()

	results, err := h.admin.SearchKnowledge(c.Request.Context(), query, topK)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	durationMs := time.Since(start).Milliseconds()

	respondOK(c, gin.H{
		"query":       query,
		"top_k":       topK,
		"results":     results,
		"duration_ms": durationMs,
	})
}

// GetStats 获取仪表盘统计数据
func (h *AdminHandler) GetStats(c *gin.Context) {
	daysStr := c.DefaultQuery("days", "7")
	days, err := strconv.Atoi(daysStr)
	if err != nil || (days != 7 && days != 30) {
		days = 7
	}

	stats, err := h.admin.GetDashboardStats(c.Request.Context(), days)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	respondOK(c, stats)
}

func pagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return page, pageSize
}

func paged(items any, total int, page int, pageSize int) gin.H {
	return gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}
}
