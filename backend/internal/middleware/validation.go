package middleware

import (
	"bytes"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	// MaxBodySize limits the request body size to prevent memory exhaustion
	MaxBodySize = 64 * 1024 // 64 KB

	// MaxWidgetMessageLength limits widget message content length
	MaxWidgetMessageLength = 4000 // characters

	// MaxAdminMessageLength limits admin message content length
	MaxAdminMessageLength = 2000 // characters
)

// BodySizeLimit enforces maximum request body size
func BodySizeLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > MaxBodySize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "PAYLOAD_TOO_LARGE",
					"message": "Request body exceeds 64KB limit",
				},
			})
			c.Abort()
			return
		}

		// Wrap the request body with a limited reader
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodySize)
		c.Next()
	}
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
						"max_length":     maxLength,
						"actual_length":  charCount,
						"exceeded_by":    charCount - maxLength,
					},
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
