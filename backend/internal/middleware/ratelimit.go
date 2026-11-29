package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimiter provides Redis-based rate limiting for public endpoints
type RateLimiter struct {
	redis *redis.Client
}

// NewRateLimiter creates a new rate limiter with Redis backend
func NewRateLimiter(redis *redis.Client) *RateLimiter {
	return &RateLimiter{redis: redis}
}

// MessageRateLimit enforces message creation rate limits:
// - Widget: 20 messages per minute per visitor
// - Admin: 20 messages per minute per admin token
func (rl *RateLimiter) MessageRateLimit(source string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var key string
		switch source {
		case "widget":
			visitorID := c.GetHeader("X-Chatio-Visitor-ID")
			if visitorID == "" {
				visitorID, _ = readJSONBodyString(c, "visitor_id")
			}
			if visitorID == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"error": map[string]string{
						"code":    "VALIDATION_ERROR",
						"message": "visitor_id is required",
					},
				})
				c.Abort()
				return
			}
			key = fmt.Sprintf("ratelimit:message:widget:%s", visitorID)
		case "admin":
			adminToken := c.GetHeader("X-Admin-Token")
			if adminToken == "" {
				if auth := c.GetHeader("Authorization"); strings.HasPrefix(auth, "Bearer ") {
					adminToken = strings.TrimPrefix(auth, "Bearer ")
				}
			}
			if adminToken == "" {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error": map[string]string{
						"code":    "UNAUTHORIZED",
						"message": "admin token required",
					},
				})
				c.Abort()
				return
			}
			// 对令牌做单向哈希后再写入 Redis Key，避免明文出现在 Redis 日志或监控中
			key = fmt.Sprintf("ratelimit:message:admin:%s", hashRateLimitSubject(adminToken))
		default:
			c.Next()
			return
		}

		allowed, err := rl.checkLimit(c.Request.Context(), key, 20, time.Minute)
		if err != nil {
			// Log error but allow the request (fail open)
			c.Next()
			return
		}

		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many messages, please try again later",
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// readJSONBodyString extracts a string field while preserving the body for the
// next middleware and the handler. Widget clients normally send identity in
// headers, but preserving the JSON fallback keeps the HTTP API backwards
// compatible for integrations that only send the documented body fields.
func readJSONBodyString(c *gin.Context, field string) (string, bool) {
	if c.Request.Body == nil {
		return "", false
	}

	body, err := io.ReadAll(c.Request.Body)
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil || len(body) == 0 {
		return "", false
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", false
	}

	raw, ok := payload[field]
	if !ok {
		return "", false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	value = strings.TrimSpace(value)
	return value, value != ""
}

// ConversationRateLimit enforces conversation creation limits:
// - 10 conversations per minute per IP address
func (rl *RateLimiter) ConversationRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:conversation:ip:%s", ip)

		allowed, err := rl.checkLimit(c.Request.Context(), key, 10, time.Minute)
		if err != nil {
			// Log error but allow the request (fail open)
			c.Next()
			return
		}

		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Too many conversation creations, please try again later",
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// SSEConcurrencyLimit enforces concurrent SSE connection limits:
// - Maximum 2 concurrent SSE connections per visitor+conversation
func (rl *RateLimiter) SSEConcurrencyLimit(source string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var key string
		switch source {
		case "widget":
			visitorID := c.GetHeader("X-Chatio-Visitor-ID")
			conversationID := c.Param("conversation_id")
			if visitorID == "" || conversationID == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"error": map[string]string{
						"code":    "VALIDATION_ERROR",
						"message": "visitor_id and conversation_id are required",
					},
				})
				c.Abort()
				return
			}
			key = fmt.Sprintf("sse:concurrent:widget:%s:%s", visitorID, conversationID)
		case "admin":
			conversationID := c.Param("conversation_id")
			if conversationID == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"error": map[string]string{
						"code":    "VALIDATION_ERROR",
						"message": "conversation_id is required",
					},
				})
				c.Abort()
				return
			}
			key = fmt.Sprintf("sse:concurrent:admin:%s", conversationID)
		default:
			c.Next()
			return
		}

		// Try to increment the counter
		count, err := rl.redis.Incr(c.Request.Context(), key).Result()
		if err != nil {
			// Fail open
			c.Next()
			return
		}

		// Set expiration on first increment
		if count == 1 {
			rl.redis.Expire(c.Request.Context(), key, 10*time.Minute)
		}

		if count > 2 {
			// Decrement back since we're rejecting
			rl.redis.Decr(c.Request.Context(), key)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error": map[string]string{
					"code":    "TOO_MANY_CONNECTIONS",
					"message": "Maximum concurrent SSE connections exceeded",
				},
			})
			c.Abort()
			return
		}

		c.Next()

		// c.Next returns when the streaming handler exits. Clean up synchronously
		// so every accepted connection has exactly one matching decrement.
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		remaining, err := rl.redis.Decr(cleanupCtx, key).Result()
		if err == nil && remaining <= 0 {
			rl.redis.Del(cleanupCtx, key)
		}
	}
}

// checkLimit 使用固定时间窗口限流：仅在窗口首次计数（或缺失 TTL 时）设置过期时间，
// 避免每次请求都刷新 TTL 导致持续重试被无限延长封禁。
func (rl *RateLimiter) checkLimit(ctx context.Context, key string, maxRequests int, window time.Duration) (bool, error) {
	count, err := rl.redis.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if count == 1 {
		_ = rl.redis.Expire(ctx, key, window).Err()
	} else if ttl, ttlErr := rl.redis.TTL(ctx, key).Result(); ttlErr == nil && ttl < 0 {
		// 防止首次 INCR 与 EXPIRE 之间进程异常导致永久无过期时间
		_ = rl.redis.Expire(ctx, key, window).Err()
	}

	return count <= int64(maxRequests), nil
}

func hashRateLimitSubject(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:8])
}
