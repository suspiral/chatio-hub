package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"chatio-hub/backend/internal/config"
)

func CORS(cfg config.CORSConfig) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(cfg.AllowedOrigins))
	allowAll := false
	for _, origin := range cfg.AllowedOrigins {
		if origin == "*" {
			allowAll = true
			continue
		}
		allowed[origin] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		// Widget endpoints are designed to be embedded on customer sites. Their
		// actual requests are authorized by site_key/visitor_id and the
		// site-specific Origin validator, while preflight requests are handled
		// here before route middleware runs.
		isWidgetRequest := strings.HasPrefix(c.Request.URL.Path, "/api/widget/")
		if origin != "" && (allowAll || isWidgetRequest || isOriginAllowed(allowed, origin)) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, X-Chatio-Site-Key, X-Chatio-Visitor-ID, X-Admin-Token, Last-Event-ID")
			c.Header("Access-Control-Expose-Headers", "X-Request-ID, X-Chatio-Site-Key, X-Chatio-Visitor-ID, X-Admin-Token, Last-Event-ID")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func isOriginAllowed(allowed map[string]struct{}, origin string) bool {
	if _, ok := allowed[origin]; ok {
		return true
	}

	return false
}
