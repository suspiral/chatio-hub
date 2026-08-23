package middleware

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// SiteOriginValidator validates widget requests against configured allowed_origins
type SiteOriginValidator struct {
	getSiteSettings func(ctx context.Context, siteKey string) (allowedOrigins []string, err error)
}

// NewSiteOriginValidator creates a validator that checks Origin header against site's allowed_origins
func NewSiteOriginValidator(getSiteSettings func(ctx context.Context, siteKey string) ([]string, error)) *SiteOriginValidator {
	return &SiteOriginValidator{
		getSiteSettings: getSiteSettings,
	}
}

// ValidateOrigin checks if the request Origin is allowed for the given site
func (v *SiteOriginValidator) ValidateOrigin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract site_key from query, header, or body
		siteKey := c.Query("site_key")
		if siteKey == "" {
			siteKey = c.GetHeader("X-Chatio-Site-Key")
		}
		if siteKey == "" {
			var body map[string]interface{}
			if err := c.ShouldBindJSON(&body); err == nil {
				if sk, ok := body["site_key"].(string); ok {
					siteKey = sk
				}
				// Store parsed body for reuse
				c.Set("parsed_body", body)
			}
		}

		if siteKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "VALIDATION_ERROR",
					"message": "site_key is required",
				},
			})
			c.Abort()
			return
		}

		// Get site settings
		allowedOrigins, err := v.getSiteSettings(c.Request.Context(), siteKey)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "SITE_NOT_FOUND",
					"message": "Invalid site_key",
				},
			})
			c.Abort()
			return
		}

		// If allowed_origins is empty, allow all origins (backward compatibility)
		if len(allowedOrigins) == 0 {
			c.Next()
			return
		}

		// Get request origin
		origin := c.GetHeader("Origin")
		if origin == "" {
			// Also check Referer as fallback
			referer := c.GetHeader("Referer")
			if referer != "" {
				if parsed, err := url.Parse(referer); err == nil {
					origin = parsed.Scheme + "://" + parsed.Host
				}
			}
		}

		if origin == "" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "ORIGIN_REQUIRED",
					"message": "Origin header is required",
				},
			})
			c.Abort()
			return
		}

		// Normalize origin (remove trailing slash)
		origin = strings.TrimSuffix(origin, "/")

		// Check if origin is allowed
		allowed := false
		for _, allowedOrigin := range allowedOrigins {
			// Normalize allowed origin
			allowedOrigin = strings.TrimSuffix(allowedOrigin, "/")

			// Support wildcard subdomains (e.g., "*.example.com")
			if strings.HasPrefix(allowedOrigin, "*.") {
				domain := allowedOrigin[2:] // Remove "*."
				if matchesWildcardDomain(origin, domain) {
					allowed = true
					break
				}
			} else if origin == allowedOrigin {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "ORIGIN_NOT_ALLOWED",
					"message": "Origin is not allowed for this site",
				},
				"debug": gin.H{
					"origin":          origin,
					"allowed_origins": allowedOrigins,
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// matchesWildcardDomain checks if origin matches a wildcard domain pattern
// e.g., "https://app.example.com" matches "example.com"
func matchesWildcardDomain(origin, domain string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	host := parsed.Host
	// Remove port if present
	if colonIdx := strings.LastIndex(host, ":"); colonIdx != -1 {
		host = host[:colonIdx]
	}

	// Check if host ends with domain
	return strings.HasSuffix(host, "."+domain) || host == domain
}
