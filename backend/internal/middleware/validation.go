package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	// MaxBodySize limits the request body size to prevent memory exhaustion
	MaxBodySize = 64 * 1024 // 64 KB

	// MaxKnowledgeBodySize 允许上传较大的 Markdown 知识库文档
	MaxKnowledgeBodySize = 2 * 1024 * 1024 // 2 MB

	// MaxWidgetMessageLength limits widget message content length
	MaxWidgetMessageLength = 4000 // characters

	// MaxAdminMessageLength limits admin message content length
	MaxAdminMessageLength = 2000 // characters
)

// BodySizeLimit enforces the default 64KB maximum request body size
func BodySizeLimit() gin.HandlerFunc {
	return BodySizeLimitBytes(MaxBodySize)
}

// BodySizeLimitBytes 按指定字节上限限制请求体大小
func BodySizeLimitBytes(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = MaxBodySize
	}
	limitLabel := formatBodySizeLimit(maxBytes)
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "PAYLOAD_TOO_LARGE",
					"message": fmt.Sprintf("Request body exceeds %s limit", limitLabel),
				},
			})
			c.Abort()
			return
		}

		// Wrap the request body with a limited reader
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

func formatBodySizeLimit(maxBytes int64) string {
	if maxBytes >= 1024*1024 && maxBytes%(1024*1024) == 0 {
		return fmt.Sprintf("%dMB", maxBytes/(1024*1024))
	}
	if maxBytes >= 1024 && maxBytes%1024 == 0 {
		return fmt.Sprintf("%dKB", maxBytes/1024)
	}
	return fmt.Sprintf("%dB", maxBytes)
}

// MessageContentLimit validates message content length based on source
func MessageContentLimit(source string) gin.HandlerFunc {
	var maxLength int
	switch source {
	case "widget":
		maxLength = MaxWidgetMessageLength
	case "admin":
		maxLength = MaxAdminMessageLength
	default:
		// No limit for other sources
		return func(c *gin.Context) { c.Next() }
	}

	return func(c *gin.Context) {
		// Read body once
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "INVALID_REQUEST",
					"message": "Failed to read request body",
				},
			})
			c.Abort()
			return
		}

		// Restore body for downstream handlers
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// Parse JSON to extract content field
		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			// Invalid JSON will be caught by handler
			c.Next()
			return
		}

		// Restore body again after binding
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// Check content length
		if content, ok := body["content"].(string); ok {
			charCount := utf8.RuneCountInString(content)
			if charCount > maxLength {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"error": map[string]string{
						"code":    "MESSAGE_TOO_LONG",
						"message": "Message content exceeds maximum length",
					},
					"details": gin.H{
						"max_length":    maxLength,
						"actual_length": charCount,
						"exceeded_by":   charCount - maxLength,
					},
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
