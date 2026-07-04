package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"chatio-hub/backend/internal/service"
)

// KnowledgeHandler exposes the document knowledge base CRUD + reindex over the
// admin API. All routes sit behind the admin token middleware.
type KnowledgeHandler struct {
	knowledge *service.KnowledgeService
}

func NewKnowledgeHandler(knowledge *service.KnowledgeService) *KnowledgeHandler {
	return &KnowledgeHandler{knowledge: knowledge}
}

type createDocumentRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	SourceType string `json:"source_type"`
	SourceURL  string `json:"source_url"`
}

func (h *KnowledgeHandler) ListDocuments(c *gin.Context) {
	page, pageSize := pagination(c)
	items, total, err := h.knowledge.ListDocuments(c.Request.Context(), page, pageSize, c.Query("status"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, paged(items, total, page, pageSize))
}

func (h *KnowledgeHandler) CreateDocument(c *gin.Context) {
	var req createDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	doc, err := h.knowledge.CreateDocument(c.Request.Context(), service.CreateDocumentInput{
		Title:      req.Title,
		Content:    req.Content,
		SourceType: req.SourceType,
		SourceURL:  req.SourceURL,
	})
	if err != nil {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	// 200 even if indexing failed: the document exists with status=failed, and
	// the body tells the caller why. 500 would imply the request itself failed.
	respondOK(c, doc)
}

func (h *KnowledgeHandler) GetDocument(c *gin.Context) {
	doc, err := h.knowledge.GetDocument(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, http.StatusNotFound, "NOT_FOUND", "document not found")
		return
	}
	respondOK(c, doc)
}

func (h *KnowledgeHandler) DeleteDocument(c *gin.Context) {
	if err := h.knowledge.DeleteDocument(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{"deleted": true})
}

func (h *KnowledgeHandler) ReindexDocument(c *gin.Context) {
	doc, err := h.knowledge.ReindexDocument(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, doc)
}

func (h *KnowledgeHandler) ListChunks(c *gin.Context) {
	chunks, err := h.knowledge.ListChunks(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	respondOK(c, gin.H{"items": chunks})
}
