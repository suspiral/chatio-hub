package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// buildOriginChecker returns a CheckOrigin function that honours the configured
// allowed origins. When the config is empty or contains "*" (the development
// default) it allows any origin so the local widget demo keeps working. In a
// production deployment the operator is expected to set CORS_ALLOWED_ORIGINS to
// the concrete hostnames that may embed the widget, at which point the WS
// handshake rejects cross-origin connections just like the HTTP CORS middleware.
//
// NOTE: per-site origin enforcement (from widget_settings.allowed_origins) and
// visitor-token authentication on the WS endpoint are intentionally left as a
// follow-up; today any client that knows a conversation_id can subscribe to its
// message push. This is acceptable for the MVP demo but must be tightened before
// production. Tracking as a known security debt item.
func buildOriginChecker(allowedOrigins []string) func(*http.Request) bool {
	allowAll := len(allowedOrigins) == 0
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if o == "*" {
			allowAll = true
			continue
		}
		allowed[o] = struct{}{}
	}
	return func(r *http.Request) bool {
		if allowAll {
			return true
		}
		origin := r.Header.Get("Origin")
		if origin == "" {
			// Non-browser clients (e.g. curl) have no Origin; allow them through
			// the upgrader. Auth is the real gate, not Origin.
			return true
		}
		_, ok := allowed[origin]
		return ok
	}
}

// HandleWebSocket upgrades the widget client to a WebSocket connection and
// registers it with the hub so it receives message push events for the given
// conversation.
func HandleWebSocket(hub *Hub, allowedOrigins []string) gin.HandlerFunc {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     buildOriginChecker(allowedOrigins),
	}
	return func(c *gin.Context) {
		conversationID := c.Param("conversation_id")
		if conversationID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "conversation_id required"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := NewClient(hub, conn, conversationID)
		hub.Register(client)

		go client.WritePump()
		go client.ReadPump()
	}
}
