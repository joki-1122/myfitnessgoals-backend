package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.AdminPaymentService = (*AdminPaymentService)(nil)

type AdminPaymentService struct {
	paymentRepo repositories.PaymentRepository
	logger      logging.UnifiedLogger
}

func NewAdminPayment(
	paymentRepo repositories.PaymentRepository,
	logger logging.UnifiedLogger,
) interfaces.AdminPaymentService {
	return &AdminPaymentService{
		paymentRepo: paymentRepo,
		logger:      logger,
	}
}

func (s *AdminPaymentService) GetPaymentQueue(ctx context.Context, page, pageSize int, statuses []string, search string, from, to *time.Time) (dtos.PaginatedResponse[dtos.PaymentQueueItemDto], error) {
	items, total, err := s.paymentRepo.GetQueuePaginated(ctx, page, pageSize, statuses, search, from, to)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch payment queue", zap.Error(err))
		return dtos.PaginatedResponse[dtos.PaymentQueueItemDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToPaymentQueueItemDtos(items), page, pageSize, total), nil
}

func (s *AdminPaymentService) GetInvoiceByID(ctx context.Context, id uuid.UUID) (dtos.PaymentQueueItemDto, error) {
	item, err := s.paymentRepo.GetQueueItemByID(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch invoice by ID", zap.String("id", id.String()), zap.Error(err))
		return dtos.PaymentQueueItemDto{}, err
	}

	return dtos.ToPaymentQueueItemDto(item), nil
}

func (s *AdminPaymentService) GetTrainerInvoices(ctx context.Context, trainerID uuid.UUID, page, pageSize int, statuses []string, from, to *time.Time) (dtos.PaginatedResponse[dtos.PaymentQueueItemDto], error) {
	items, total, err := s.paymentRepo.GetByTrainerIDPaginated(ctx, trainerID, page, pageSize, statuses, from, to)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch trainer invoices", zap.String("trainer_id", trainerID.String()), zap.Error(err))
		return dtos.PaginatedResponse[dtos.PaymentQueueItemDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToPaymentQueueItemDtos(items), page, pageSize, total), nil
}
