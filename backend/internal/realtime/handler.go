package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"chatio-hub/backend/internal/model"
)

// MessageRepository defines methods needed to fetch historical messages
type MessageRepository interface {
	ListMessages(ctx context.Context, conversationID string, afterID string, limit int) ([]model.Message, error)
}

// HandleSSE handles Server-Sent Events connections
// It keeps the connection open and streams events as they arrive
func HandleSSE(broker *Broker, repo MessageRepository, conversationID, clientType string, lastEventID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set SSE headers
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no") // Disable nginx buffering

		// Get the ResponseWriter's flusher
		flusher, ok := c.Writer.(http.Flusher)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming not supported"})
			return
		}

		// Subscribe to events for this conversation
		sub := broker.Subscribe(conversationID, clientType, lastEventID)
		defer broker.Unsubscribe(sub)

		// Send initial connection event
		fmt.Fprintf(c.Writer, "event: connected\n")
		fmt.Fprintf(c.Writer, "data: {\"status\":\"connected\"}\n\n")
		flusher.Flush()

		// If client reconnected with Last-Event-ID, fetch and send missed messages
		if lastEventID != "" && repo != nil {
			missedMessages, err := repo.ListMessages(c.Request.Context(), conversationID, lastEventID, 50)
			if err == nil && len(missedMessages) > 0 {
				for _, msg := range missedMessages {
					// Send each missed message as an SSE event
					eventData := map[string]interface{}{
						"conversation_id": conversationID,
						"message_id":      msg.ID,
						"message": map[string]interface{}{
							"id":          msg.ID,
							"content":     msg.Content,
							"sender_type": msg.SenderType,
							"created_at":  msg.CreatedAt,
						},
					}
					dataJSON, _ := json.Marshal(eventData)
					fmt.Fprintf(c.Writer, "id: %s\n", msg.ID)
					fmt.Fprintf(c.Writer, "event: message\n")
					fmt.Fprintf(c.Writer, "data: %s\n\n", dataJSON)
					flusher.Flush()
				}
			}
		}

		// Stream events until client disconnects or context is cancelled
		ctx := c.Request.Context()

		// Send keep-alive pings every 30 seconds
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-sub.ctx.Done():
				return
			case event := <-sub.Events:
				// Send the event
				if event.ID != "" {
					fmt.Fprintf(c.Writer, "id: %s\n", event.ID)
				}
				if event.Event != "" {
					fmt.Fprintf(c.Writer, "event: %s\n", event.Event)
				}
				fmt.Fprintf(c.Writer, "data: %s\n\n", event.Data)
				flusher.Flush()
			case <-ticker.C:
				// Send keep-alive ping
				fmt.Fprintf(c.Writer, ": ping\n\n")
				flusher.Flush()
			}
		}
	}
}

// WidgetSSEAuth validates widget SSE connection using headers
func WidgetSSEAuth(getConversation func(ctx context.Context, id string) (conv struct {
	VisitorID string
	SiteKey   string
}, err error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		conversationID := c.Param("conversation_id")
		if conversationID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "conversation_id required"})
			c.Abort()
			return
		}

		visitorID := c.GetHeader("X-Chatio-Visitor-ID")
		siteKey := c.GetHeader("X-Chatio-Site-Key")
		if visitorID == "" || siteKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing visitor credentials"})
			c.Abort()
			return
		}

		// Verify the visitor owns this conversation
		conv, err := getConversation(c.Request.Context(), conversationID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "conversation not found"})
			c.Abort()
			return
		}

		if conv.VisitorID != visitorID || conv.SiteKey != siteKey {
			c.JSON(http.StatusForbidden, gin.H{"error": "not authorized for this conversation"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminSSEAuth validates admin SSE connection using token header
func AdminSSEAuth(adminToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-Admin-Token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing admin token"})
			c.Abort()
			return
		}

		if token != adminToken {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid admin token"})
			c.Abort()
			return
		}

		c.Next()
	}
}
