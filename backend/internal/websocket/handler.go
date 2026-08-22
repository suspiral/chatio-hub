package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WSAuthFunc authorizes a WebSocket handshake for the given conversation. It
// lets the router plug in different rules per endpoint (visitor proves
// ownership of the conversation; admin proves an admin token) without coupling
// this package to the repository or token configuration.
type WSAuthFunc func(c *gin.Context, conversationID string) bool

// buildOriginChecker returns a CheckOrigin function that honours the configured
// allowed origins. When the config is empty or contains "*" (the development
// default) it allows any origin so the local widget demo keeps working. In a
// production deployment the operator is expected to set CORS_ALLOWED_ORIGINS to
// the concrete hostnames that may embed the widget, at which point the WS
// handshake rejects cross-origin connections just like the HTTP CORS middleware.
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

// HandleWebSocket upgrades a client to a WebSocket connection and registers it
// with the hub so it receives message push events for the given conversation.
//
// authorize is called before the upgrade; returning false rejects the handshake
// with 403. Browser WebSocket clients cannot set custom headers on the
// handshake, so authorization uses query parameters (visitor_id for the widget
// endpoint, token for the admin endpoint) rather than Authorization headers.
//
// clientType indicates whether this is a widget (public) or admin connection,
// which determines whether the client receives sanitized or full execution traces.
func HandleWebSocket(hub *Hub, allowedOrigins []string, authorize WSAuthFunc, clientType ClientType) gin.HandlerFunc {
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

		if authorize != nil && !authorize(c, conversationID) {
			c.JSON(http.StatusForbidden, gin.H{"error": "not authorized for this conversation"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := NewClient(hub, conn, conversationID, clientType)
		hub.Register(client)

		go client.WritePump()
		go client.ReadPump()
	}
}
