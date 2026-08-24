package messaging

import (
	"time"

	"github.com/redis/go-redis/v9"
)

// Client 是统一的消息基础设施入口，封装 Redis Stream 和 Pub/Sub
type Client struct {
	redis          *redis.Client
	pendingMinIdle time.Duration
}

// NewClient 创建消息客户端
func NewClient(redisClient *redis.Client) *Client {
	return &Client{
		redis:          redisClient,
		pendingMinIdle: defaultPendingMinIdle,
	}
}
