package gateway

import "context"

type NotificationPublisher interface {
	Publish(ctx context.Context, channel, payload string) error
}

// NoopNotificationPublisher is a NotificationPublisher that discards every
// publish. Wire it explicitly where notification fan-out is not desired (e.g.
// tests) so the dependency is always satisfied and callers never need a nil
// check.
type NoopNotificationPublisher struct{}

var _ NotificationPublisher = NoopNotificationPublisher{}

func (NoopNotificationPublisher) Publish(context.Context, string, string) error {
	return nil
}
