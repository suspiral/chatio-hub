package api

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"chatio-hub/backend/internal/model"
	"chatio-hub/backend/internal/service"
)

type AdminHandler struct {
	admin *service.AdminService
}

func NewAdminHandler(admin *service.AdminService) *AdminHandler {
	return &AdminHandler{admin: admin}
}

func (h *AdminHandler) ListFAQs(c *gin.Context) {
	page, pageSize := pagination(c)
	var enabled *bool
	if raw := c.Query("enabled"); raw != "" {
		parsed, _ := strconv.ParseBool(raw)
		enabled = &parsed
	}
	items, total, err := h.admin.ListFAQs(c.Request.Context(), page, pageSize, c.Query("keyword"), enabled)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, paged(items, total, page, pageSize))
}

type faqRequest struct {
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
	Keywords []string `json:"keywords"`
	Enabled  *bool    `json:"enabled"`
	Priority int      `json:"priority"`
}

func (h *AdminHandler) CreateFAQ(c *gin.Context) {
	var req faqRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	item, err := h.admin.CreateFAQ(c.Request.Context(), model.FAQ{
		Question: req.Question,
		Answer:   req.Answer,
		Keywords: req.Keywords,
		Enabled:  enabled,
		Priority: req.Priority,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, item)
}

func (h *AdminHandler) UpdateFAQ(c *gin.Context) {
	var req faqRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	item, err := h.admin.UpdateFAQ(c.Request.Context(), model.FAQ{
		ID:       c.Param("faq_id"),
		Question: req.Question,
		Answer:   req.Answer,
		Keywords: req.Keywords,
		Enabled:  enabled,
		Priority: req.Priority,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, item)
}

func (h *AdminHandler) DeleteFAQ(c *gin.Context) {
	if err := h.admin.DeleteFAQ(c.Request.Context(), c.Param("faq_id")); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{"deleted": true})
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
	items, err := h.admin.ListMessages(c.Request.Context(), c.Param("conversation_id"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{"items": items})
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
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, item)
}

func (h *AdminHandler) ListAPILogs(c *gin.Context) {
	page, pageSize := pagination(c)
	items, total, err := h.admin.ListAPILogs(c.Request.Context(), page, pageSize, c.Query("conversation_id"), c.Query("status"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, paged(items, total, page, pageSize))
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
	item, err := h.admin.GetAIProviderSettings(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	// Mask API key for security
	hasAPIKey := item.APIKey != ""
	item.APIKey = ""
	respondOK(c, gin.H{
		"id":              item.ID,
		"name":            item.Name,
		"provider_type":   item.ProviderType,
		"base_url":        item.BaseURL,
		"model":           item.Model,
		"timeout_seconds": item.TimeoutSeconds,
		"enabled":         item.Enabled,
		"has_api_key":     hasAPIKey,
		"created_at":      item.CreatedAt,
		"updated_at":      item.UpdatedAt,
	})
}

func (h *AdminHandler) UpdateAIProviderSettings(c *gin.Context) {
	var req struct {
		Name           string `json:"name"`
		ProviderType   string `json:"provider_type"`
		BaseURL        string `json:"base_url"`
		Model          string `json:"model"`
		APIKey         string `json:"api_key"`
		TimeoutSeconds int    `json:"timeout_seconds"`
		Enabled        bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	apiKeyChanged := strings.TrimSpace(req.APIKey) != ""
	settings := model.AIProviderSettings{
		Name:           req.Name,
		ProviderType:   req.ProviderType,
		BaseURL:        req.BaseURL,
		Model:          req.Model,
		APIKey:         strings.TrimSpace(req.APIKey),
		TimeoutSeconds: req.TimeoutSeconds,
		Enabled:        req.Enabled,
	}

	item, err := h.admin.UpdateAIProviderSettings(c.Request.Context(), settings)
	if err != nil {
		slog.Error("update ai provider settings failed",
			"provider", req.ProviderType,
			"model", req.Model,
			"base_url", req.BaseURL,
			"enabled", req.Enabled,
			"api_key_changed", apiKeyChanged,
			"err", err,
		)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	// Mask API key in response
	hasAPIKey := item.APIKey != ""
	item.APIKey = ""
	slog.Info("ai provider settings updated",
		"provider", item.ProviderType,
		"model", item.Model,
		"base_url", item.BaseURL,
		"enabled", item.Enabled,
		"has_api_key", hasAPIKey,
		"api_key_changed", apiKeyChanged,
	)
	respondOK(c, gin.H{
		"id":              item.ID,
		"name":            item.Name,
		"provider_type":   item.ProviderType,
		"base_url":        item.BaseURL,
		"model":           item.Model,
		"timeout_seconds": item.TimeoutSeconds,
		"enabled":         item.Enabled,
		"has_api_key":     hasAPIKey,
		"created_at":      item.CreatedAt,
		"updated_at":      item.UpdatedAt,
	})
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
