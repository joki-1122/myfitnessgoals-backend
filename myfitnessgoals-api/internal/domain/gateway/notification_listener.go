package gateway

import "context"

type Notification struct {
	Channel string
	Payload string
}

type NotificationListener interface {
	Listen(ctx context.Context, channel string) (<-chan Notification, error)
}
