package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type MessageRepository interface {
	SaveMessage(ctx context.Context, message *entities.Message) error
	GetById(ctx context.Context, messageId uuid.UUID) (*entities.Message, error)
	Sync(ctx context.Context, chatId uuid.UUID, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Message, error)
	GetOlderMessages(ctx context.Context, chatId uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error)
	CreateMessageAsset(ctx context.Context, messageAsset *entities.MessageAsset) error
	GetMessageAssets(ctx context.Context, messageId uuid.UUID) ([]entities.MessageAsset, error)
	Transaction(ctx context.Context, fn func(context.Context, MessageRepository) error) error
	MarkMessageAsSeen(ctx context.Context, messageId uuid.UUID) error
	MarkChatMessagesAsSeen(ctx context.Context, chatId uuid.UUID, receiverId uuid.UUID) error
	// DeleteMessage marks the message deleted (#314): it sets deleted_at and
	// updated_at (so delta sync delivers the change), clears the text and
	// removes its attachments. It returns the removed attachment URLs so the
	// files can be deleted from storage.
	DeleteMessage(ctx context.Context, messageId uuid.UUID, deletedAt time.Time) ([]string, error)
}
