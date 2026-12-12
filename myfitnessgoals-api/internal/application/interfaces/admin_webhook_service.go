package interfaces

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/dtos"
)

type AdminWebhookService interface {
	GetWebhookEventsPaginated(ctx context.Context, page, pageSize int, from, to *time.Time, category string) (dtos.PaginatedResponse[dtos.WebhookEventDto], error)
	GetWebhookStats(ctx context.Context, from, to *time.Time) (dtos.WebhookStatsDto, error)
}
