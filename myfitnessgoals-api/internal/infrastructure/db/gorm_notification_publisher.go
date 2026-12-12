package db

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/gateway"
)

var _ gateway.NotificationPublisher = (*GormNotificationPublisher)(nil)

type GormNotificationPublisher struct {
	db *gorm.DB
}

func NewGormNotificationPublisher(db *gorm.DB) *GormNotificationPublisher {
	return &GormNotificationPublisher{db: db}
}

func (p *GormNotificationPublisher) Publish(ctx context.Context, channel, payload string) error {
	if err := p.db.WithContext(ctx).Exec("SELECT pg_notify(?, ?)", channel, payload).Error; err != nil {
		return fmt.Errorf("pg_notify on channel %s: %w", channel, err)
	}
	return nil
}
