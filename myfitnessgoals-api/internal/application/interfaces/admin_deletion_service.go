package interfaces

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/dtos"
)

type AdminDeletionService interface {
	GetDeletionRecordsPaginated(ctx context.Context, page, pageSize int, status, accountType, search string, from, to *time.Time) (dtos.PaginatedResponse[dtos.AccountDeletionRecordDto], error)
}
