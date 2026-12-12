package services

import (
	"context"
	"time"

	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.AdminWebhookService = (*AdminWebhookService)(nil)

type AdminWebhookService struct {
	webhookRepo repositories.WebhookEventRepository
	logger      logging.UnifiedLogger
}

func NewAdminWebhook(
	webhookRepo repositories.WebhookEventRepository,
	logger logging.UnifiedLogger,
) interfaces.AdminWebhookService {
	return &AdminWebhookService{
		webhookRepo: webhookRepo,
		logger:      logger,
	}
}

func (s *AdminWebhookService) GetWebhookEventsPaginated(ctx context.Context, page, pageSize int, from, to *time.Time, category string) (dtos.PaginatedResponse[dtos.WebhookEventDto], error) {
	events, total, err := s.webhookRepo.GetPaginated(ctx, page, pageSize, from, to, category)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch webhook events", zap.Error(err))
		return dtos.PaginatedResponse[dtos.WebhookEventDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToWebhookEventDtos(events), page, pageSize, total), nil
}

func (s *AdminWebhookService) GetWebhookStats(ctx context.Context, from, to *time.Time) (dtos.WebhookStatsDto, error) {
	counts, err := s.webhookRepo.GetEventTypeCounts(ctx, from, to)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch webhook event type counts", zap.Error(err))
		return dtos.WebhookStatsDto{}, err
	}

	return dtos.ToWebhookStatsDto(counts), nil
}
