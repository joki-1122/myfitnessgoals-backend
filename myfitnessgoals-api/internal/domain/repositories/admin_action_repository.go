package repositories

import (
	"context"

	"myfitnessgoals-api/internal/domain/entities"
)

type AdminActionRepository interface {
	Create(ctx context.Context, action *entities.AdminAction) error
	GetPaginated(ctx context.Context, page, pageSize int) ([]entities.AdminAction, int64, error)
}
