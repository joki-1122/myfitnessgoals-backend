package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ChatRepository interface {
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, participantId uuid.UUID) ([]entities.Chat, error)
	GetChatById(ctx context.Context, id uuid.UUID) (*entities.Chat, error)
	GetByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (*entities.Chat, error)
	Create(ctx context.Context, chat *entities.Chat) error
	GetAll(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error)
}
