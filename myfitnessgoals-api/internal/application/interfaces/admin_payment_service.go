package interfaces

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type AdminPaymentService interface {
	GetPaymentQueue(ctx context.Context, page, pageSize int, statuses []string, search string, from, to *time.Time) (dtos.PaginatedResponse[dtos.PaymentQueueItemDto], error)
	GetInvoiceByID(ctx context.Context, id uuid.UUID) (dtos.PaymentQueueItemDto, error)
	GetTrainerInvoices(ctx context.Context, trainerID uuid.UUID, page, pageSize int, statuses []string, from, to *time.Time) (dtos.PaginatedResponse[dtos.PaymentQueueItemDto], error)
}
