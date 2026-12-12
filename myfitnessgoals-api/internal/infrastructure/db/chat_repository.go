package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
)

type GormChatRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormChatRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormChatRepository {
	return &GormChatRepository{db: db, logger: logger}
}

// ListPage returns one keyset-paginated page of the user's non-deleted chats,
// ordered by most-recent activity first (chats.updated_at DESC, id DESC). A user
// is only ever on one side of a chat, so we filter by the role's own column and
// ride the existing (trainer_id, updated_at) / (client_id, updated_at) indexes.
//
// cursorUpdatedAt/cursorId are the keyset anchor from the previous page (both nil
// for the first page); rows strictly older than the anchor are returned. Pass
// limit+1 to detect whether a further page exists.
func (repo *GormChatRepository) ListPage(
	ctx context.Context,
	participantId uuid.UUID,
	isTrainer bool,
	cursorUpdatedAt *time.Time,
	cursorId *uuid.UUID,
	limit int,
) ([]entities.Chat, error) {
	if limit <= 0 {
		return []entities.Chat{}, nil
	}

	q := repo.db.WithContext(ctx).Where("deleted_at IS NULL")
	if isTrainer {
		q = q.Where("trainer_id = ?", participantId)
	} else {
		q = q.Where("client_id = ?", participantId)
	}
	if cursorUpdatedAt != nil && cursorId != nil {
		// Row-value comparison: strictly past the anchor in (updated_at, id) DESC order.
		q = q.Where("(updated_at, id) < (?, ?)", *cursorUpdatedAt, *cursorId)
	}

	var dbChats []Chat
	if err := q.
		Order("updated_at DESC").
		Order("id DESC").
		Limit(limit).
		Find(&dbChats).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list chat page",
			zap.String("participant_id", participantId.String()),
			zap.Bool("is_trainer", isTrainer),
			zap.Int("limit", limit),
			zap.Error(err))
		return nil, err
	}

	return toChats(dbChats), nil
}

func (repo *GormChatRepository) GetChatById(ctx context.Context, chatId uuid.UUID) (*entities.Chat, error) {
	dbChat := Chat{}

	result := repo.db.WithContext(ctx).Where(&Chat{Id: chatId}).First(&dbChat)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, apperrors.NewNotFoundError(apperrors.ErrChatNotFound, "chat_not_found")
	}
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to get chat by ID",
			zap.String("chat_id", chatId.String()),
			zap.Error(result.Error))
		return nil, fmt.Errorf("unable to find chat")
	}

	chat := toChat(&dbChat)
	return &chat, nil
}

func (repo *GormChatRepository) GetByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (*entities.Chat, error) {
	var dbChat Chat
	result := repo.db.WithContext(ctx).
		Where("client_id = ? AND trainer_id = ?", clientId, trainerId).
		First(&dbChat)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		repo.logger.ErrorContext(ctx, "Failed to get chat by client and trainer",
			zap.String("client_id", clientId.String()),
			zap.String("trainer_id", trainerId.String()),
			zap.Error(result.Error))
		return nil, result.Error
	}

	chat := toChat(&dbChat)
	return &chat, nil
}

func (repo *GormChatRepository) Create(ctx context.Context, chat *entities.Chat) error {
	dbChat := toDbChat(chat)

	if err := repo.db.WithContext(ctx).Create(dbChat).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create chat",
			zap.String("chat_id", chat.Id.String()),
			zap.String("trainer_id", chat.TrainerId.String()),
			zap.String("client_id", chat.ClientId.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormChatRepository) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, participantId uuid.UUID) ([]entities.Chat, error) {
	var dbChats []Chat

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "").
		IsDeleted(isDeleted, "")

	builder.db = builder.db.
		Where("trainer_id = ? OR client_id = ?", participantId, participantId)

	if err := builder.db.Order("updated_at ASC").
		Limit(chunk).
		Find(&dbChats).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync chats",
			zap.String("participant_id", participantId.String()),
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	chats := toChats(dbChats)

	return chats, nil
}

func (repo *GormChatRepository) GetAll(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
	builder := NewQueryBuilder(repo.db.WithContext(ctx)).IsDeleted(isDeleted, "")
	dbChats := []Chat{}

	if err := builder.db.Where("trainer_id = ? OR client_id = ?", participantId, participantId).
		Find(&dbChats).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get all chats",
			zap.String("participant_id", participantId.String()),
			zap.Error(err))
		return nil, err
	}

	chats := toChats(dbChats)
	return chats, nil
}
