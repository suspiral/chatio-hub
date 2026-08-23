package middleware

import (
	"context"
	"fmt"
	"net/http"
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
				// Try to get from request body
				var body map[string]interface{}
				if err := c.ShouldBindJSON(&body); err == nil {
					if vid, ok := body["visitor_id"].(string); ok {
						visitorID = vid
					}
					// Reset body for handler
					c.Set("json_body", body)
				}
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
			key = fmt.Sprintf("ratelimit:message:admin:%s", adminToken)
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
			// Use a unique identifier per connection attempt
			key = fmt.Sprintf("sse:concurrent:admin:%s:%s", conversationID, c.GetHeader("X-Request-ID"))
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

		// Store key to decrement on connection close
		c.Set("sse_concurrent_key", key)

		// Register cleanup callback when connection closes
		done := c.Writer.(http.CloseNotifier).CloseNotify()
		go func() {
			<-done
			// Use background context since request context is cancelled
			rl.redis.Decr(context.Background(), key)
		}()

		c.Next()
	}
}

// checkLimit uses Redis INCR with TTL for sliding window rate limiting
func (rl *RateLimiter) checkLimit(ctx context.Context, key string, maxRequests int, window time.Duration) (bool, error) {
	pipe := rl.redis.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	count := incr.Val()
	return count <= int64(maxRequests), nil
}
