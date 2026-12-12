package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type SetRepository interface {
	CreateSet(ctx context.Context, set *entities.Set) error
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Set, error)
	GetSet(ctx context.Context, id uuid.UUID) (*entities.Set, error)
	UpdateSet(ctx context.Context, set *entities.Set) error
	DeleteSet(ctx context.Context, id uuid.UUID) error
}
