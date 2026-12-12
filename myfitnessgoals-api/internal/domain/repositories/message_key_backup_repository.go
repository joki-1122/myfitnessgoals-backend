package repositories

import (
	"context"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/entities"
)

type MessageKeyBackupRepository interface {
	Save(ctx context.Context, backup *entities.MessageKeyBackup) error
	GetByAccountID(ctx context.Context, accountId uuid.UUID) (*entities.MessageKeyBackup, error)
}
