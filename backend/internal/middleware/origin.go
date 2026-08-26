package middleware

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// SiteOriginValidator 根据站点的 allowed_origins 校验 Widget 请求来源。
type SiteOriginValidator struct {
	getSiteSettings func(ctx context.Context, siteKey string) (allowedOrigins []string, err error)
}

// NewSiteOriginValidator 创建站点来源校验器。
func NewSiteOriginValidator(getSiteSettings func(ctx context.Context, siteKey string) ([]string, error)) *SiteOriginValidator {
	return &SiteOriginValidator{
		getSiteSettings: getSiteSettings,
	}
}

// ValidateOrigin 校验当前请求的 Origin 是否属于指定站点。
func (v *SiteOriginValidator) ValidateOrigin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 优先从请求头读取 site_key，再依次尝试查询参数和 JSON 请求体。
		// JSON 辅助函数会恢复请求体，避免影响后续参数绑定。
		siteKey := c.GetHeader("X-Chatio-Site-Key")
		if siteKey == "" {
			siteKey = c.Query("site_key")
		}
		if siteKey == "" {
			siteKey, _ = readJSONBodyString(c, "site_key")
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

		// 读取站点配置。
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

		// 空白名单沿用旧行为，允许所有来源。
		if len(allowedOrigins) == 0 {
			c.Next()
			return
		}

		// 优先读取 Origin，缺失时使用 Referer 兜底。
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
			slog.Warn("Widget 请求缺少来源", "site_key", siteKey, "path", c.Request.URL.Path)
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

		// 统一移除末尾斜杠。
		origin = strings.TrimSuffix(origin, "/")

		if !isSiteOriginAllowed(origin, allowedOrigins) {
			slog.Warn(
				"Widget 请求来源未授权",
				"site_key", siteKey,
				"origin", origin,
				"allowed_origin_count", len(allowedOrigins),
				"path", c.Request.URL.Path,
			)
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

func isSiteOriginAllowed(origin string, allowedOrigins []string) bool {
	for _, allowedOrigin := range allowedOrigins {
		allowedOrigin = strings.TrimSuffix(strings.TrimSpace(allowedOrigin), "/")
		if allowedOrigin == "" {
			continue
		}

		// 支持形如 *.example.com 的子域名通配规则。
		if strings.HasPrefix(allowedOrigin, "*.") {
			if matchesWildcardDomain(origin, allowedOrigin[2:]) {
				return true
			}
			continue
		}

		if origin == allowedOrigin || equivalentLoopbackOrigins(origin, allowedOrigin) {
			return true
		}
	}
	return false
}

// equivalentLoopbackOrigins 仅在协议和端口相同的情况下，
// 将 localhost、127.0.0.1 和 ::1 视为同一个本机演示来源。
func equivalentLoopbackOrigins(origin, allowedOrigin string) bool {
	requested, requestedErr := url.Parse(origin)
	configured, configuredErr := url.Parse(allowedOrigin)
	if requestedErr != nil || configuredErr != nil {
		return false
	}
	if !isLoopbackHost(requested.Hostname()) || !isLoopbackHost(configured.Hostname()) {
		return false
	}
	return strings.EqualFold(requested.Scheme, configured.Scheme) && effectivePort(requested) == effectivePort(configured)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func effectivePort(parsed *url.URL) string {
	if port := parsed.Port(); port != "" {
		return port
	}
	if strings.EqualFold(parsed.Scheme, "https") {
		return "443"
	}
	if strings.EqualFold(parsed.Scheme, "http") {
		return "80"
	}
	return ""
}

// matchesWildcardDomain 检查来源是否匹配通配域名。
func matchesWildcardDomain(origin, domain string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	host := parsed.Hostname()
	return strings.HasSuffix(host, "."+domain) || host == domain
}
