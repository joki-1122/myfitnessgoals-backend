package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/entities"
)

type AccountDeletionRepository interface {
	Create(ctx context.Context, record *entities.AccountDeletionRecord) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status, failedStep, errorMsg string, completedAt *time.Time) error
	// GetPaginated filters by status, accountType, and emailHash (exact match on hash, not ILIKE).
	GetPaginated(ctx context.Context, page, pageSize int, status, accountType, emailHash string, from, to *time.Time) ([]entities.AccountDeletionRecord, int64, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
	CountStaleInProgress(ctx context.Context, threshold time.Duration) (int64, error)
	DeleteExpired(ctx context.Context) (int64, error)
}
