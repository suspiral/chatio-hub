package realtime

import (
	"context"

	"chatio-hub/backend/internal/messaging"
)

// messageSubscriber 用于订阅消息事件
type messageSubscriber interface {
	SubscribeMessages(context.Context, messaging.MessageHandler) error
}
