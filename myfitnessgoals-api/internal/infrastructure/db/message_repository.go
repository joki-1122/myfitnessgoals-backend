package db

import (
	"context"
	"errors"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

// GormDbMessageRepository is the standard repository for non-transactional operations.
type GormDbMessageRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

// transactionMessageRepository is used within transactions and tracks constraint deferral state.
type transactionMessageRepository struct {
	*GormDbMessageRepository
	constraintsDeferred bool
}

func NewMessageRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormDbMessageRepository {
	return &GormDbMessageRepository{
		db:     db,
		logger: logger,
	}
}

func (repo *GormDbMessageRepository) SaveMessage(ctx context.Context, message *entities.Message) error {
	dbMessage := toDbMessage(message)

	if err := repo.db.WithContext(ctx).Create(&dbMessage).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to save message",
			zap.String("message_id", message.Id.String()),
			zap.String("chat_id", message.ChatId.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormDbMessageRepository) GetById(ctx context.Context, messageId uuid.UUID) (*entities.Message, error) {
	var dbMessage Message

	if err := repo.db.
		WithContext(ctx).
		Preload("MessageAssets").
		Where("id = ?", messageId).
		First(&dbMessage).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(apperrors.ErrMessageNotFound, "message_not_found")
		}
		repo.logger.ErrorContext(ctx, "Failed to get message by ID",
			zap.String("message_id", messageId.String()),
			zap.Error(err))
		return nil, err
	}

	message := toMessage(&dbMessage)
	return &message, nil
}

func (repo *GormDbMessageRepository) Sync(ctx context.Context, chatId uuid.UUID, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Message, error) {
	var dbMessages []Message

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "").
		IsDeleted(isDeleted, "")

	builder.db = builder.db.Where("chat_id = ?", chatId)

	if err := withReplyTo(builder.db.Preload("MessageAssets")).
		Order("updated_at ASC").
		Limit(chunk).
		Find(&dbMessages).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync messages",
			zap.String("chat_id", chatId.String()),
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	messages := toMessages(dbMessages)

	return messages, nil
}

func (repo *GormDbMessageRepository) GetOlderMessages(ctx context.Context, chatId uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error) {
	var dbMessages []Message

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	if err := withReplyTo(builder.db.Preload("MessageAssets")).
		Where("chat_id = ?", chatId).
		Where("created_at < ?", lastMessageCreatedAt).
		Order("created_at DESC").
		Limit(20).Find(&dbMessages).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get older messages",
			zap.String("chat_id", chatId.String()),
			zap.Time("before", lastMessageCreatedAt),
			zap.Error(err))
		return nil, err
	}

	messages := toMessages(dbMessages)

	return messages, nil
}

// withReplyTo loads the message each reply quotes, with its attachments (#307).
func withReplyTo(db *gorm.DB) *gorm.DB {
	return db.Preload("ReplyTo").Preload("ReplyTo.MessageAssets")
}

// GetLastMessagesByChatIds returns the most recent non-deleted message for each
// of the given chats, keyed by chat id. Chats with no messages are simply absent
// from the map. Message assets are preloaded so list previews can show media.
// A single DISTINCT ON query keeps this O(1) round-trips regardless of chat count.
func (repo *GormDbMessageRepository) GetLastMessagesByChatIds(ctx context.Context, chatIds []uuid.UUID) (map[uuid.UUID]entities.Message, error) {
	result := make(map[uuid.UUID]entities.Message, len(chatIds))
	if len(chatIds) == 0 {
		return result, nil
	}

	var dbMessages []Message
	if err := repo.db.WithContext(ctx).
		Select("DISTINCT ON (chat_id) *").
		Where("chat_id IN ?", chatIds).
		Where("deleted_at IS NULL").
		Order("chat_id").
		Order("created_at DESC").
		Preload("MessageAssets").
		// The newest message also seeds the open chat on the web, so it needs its quote (#307)
		Preload("ReplyTo").
		Preload("ReplyTo.MessageAssets").
		Find(&dbMessages).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get last messages by chat IDs",
			zap.Int("count", len(chatIds)),
			zap.Error(err))
		return nil, err
	}

	for i := range dbMessages {
		result[dbMessages[i].ChatId] = toMessage(&dbMessages[i])
	}

	return result, nil
}

// CountUnreadByChatIds returns the number of unread (seen=false, non-deleted)
// messages addressed to receiverId in each of the given chats, keyed by chat id.
// Chats with no unread messages are absent from the map. One grouped query.
func (repo *GormDbMessageRepository) CountUnreadByChatIds(ctx context.Context, chatIds []uuid.UUID, receiverId uuid.UUID) (map[uuid.UUID]int, error) {
	result := make(map[uuid.UUID]int, len(chatIds))
	if len(chatIds) == 0 {
		return result, nil
	}

	type unreadRow struct {
		ChatId uuid.UUID `gorm:"column:chat_id"`
		Count  int       `gorm:"column:count"`
	}

	var rows []unreadRow
	if err := repo.db.WithContext(ctx).
		Model(&Message{}).
		Select("chat_id, COUNT(*) AS count").
		Where("chat_id IN ?", chatIds).
		Where("receiver_id = ?", receiverId).
		Where("seen = ?", false).
		Where("deleted_at IS NULL").
		Group("chat_id").
		Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count unread messages by chat IDs",
			zap.Int("count", len(chatIds)),
			zap.String("receiver_id", receiverId.String()),
			zap.Error(err))
		return nil, err
	}

	for i := range rows {
		result[rows[i].ChatId] = rows[i].Count
	}

	return result, nil
}

func (repo *GormDbMessageRepository) CreateMessageAsset(ctx context.Context, messageAsset *entities.MessageAsset) error {
	dbMessageAsset := toDbMessageAsset(messageAsset)

	if err := repo.db.WithContext(ctx).Create(&dbMessageAsset).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create message asset",
			zap.String("asset_id", messageAsset.Id.String()),
			zap.String("message_id", messageAsset.MessageId.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormDbMessageRepository) GetMessageAssets(ctx context.Context, messageId uuid.UUID) ([]entities.MessageAsset, error) {
	var dbAssets []MessageAsset

	if err := repo.db.
		WithContext(ctx).
		Where("message_id = ?", messageId).
		Find(&dbAssets).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get message assets",
			zap.String("message_id", messageId.String()),
			zap.Error(err))
		return nil, err
	}

	// Convert DB model to entity
	assets := make([]entities.MessageAsset, len(dbAssets))
	for i, a := range dbAssets {
		assets[i] = toMessageAsset(&a)
	}

	return assets, nil
}

func (repo *GormDbMessageRepository) Transaction(ctx context.Context, fn func(context.Context, repositories.MessageRepository) error) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &transactionMessageRepository{
			GormDbMessageRepository: &GormDbMessageRepository{db: tx, logger: repo.logger},
			constraintsDeferred:     false,
		}
		return fn(ctx, txRepo)
	})
}

// CreateMessageAsset overrides the base implementation to automatically defer constraints
// when called within a transaction. This allows inserting assets before the parent message.
func (repo *transactionMessageRepository) CreateMessageAsset(ctx context.Context, messageAsset *entities.MessageAsset) error {
	// Defer the FK constraint on first asset creation to allow inserting before the message exists.
	// This is safe because the constraint is DEFERRABLE INITIALLY IMMEDIATE.
	if !repo.constraintsDeferred {
		if err := repo.db.WithContext(ctx).Exec("SET CONSTRAINTS fk_message DEFERRED").Error; err != nil {
			repo.logger.ErrorContext(ctx, "Failed to defer fk_message constraint", zap.Error(err))
			return err
		}
		repo.constraintsDeferred = true
	}

	return repo.GormDbMessageRepository.CreateMessageAsset(ctx, messageAsset)
}

func (repo *GormDbMessageRepository) MarkMessageAsSeen(ctx context.Context, messageId uuid.UUID) error {
	if err := repo.db.
		WithContext(ctx).
		Model(&Message{}).
		Where("id = ?", messageId).
		Update("seen", true).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to mark message as seen",
			zap.String("message_id", messageId.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormDbMessageRepository) DeleteMessage(ctx context.Context, messageId uuid.UUID, deletedAt time.Time) ([]string, error) {
	var urls []string
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&MessageAsset{}).
			Where("message_id = ?", messageId).
			Pluck("url", &urls).Error; err != nil {
			return err
		}
		if err := tx.Where("message_id = ?", messageId).Delete(&MessageAsset{}).Error; err != nil {
			return err
		}
		return tx.Model(&Message{}).
			Where("id = ? AND deleted_at IS NULL", messageId).
			Updates(map[string]interface{}{
				"text":       "",
				"deleted_at": deletedAt,
				"updated_at": deletedAt,
			}).Error
	})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete message",
			zap.String("message_id", messageId.String()),
			zap.Error(err))
		return nil, err
	}
	return urls, nil
}

func (repo *GormDbMessageRepository) MarkChatMessagesAsSeen(ctx context.Context, chatId, receiverId uuid.UUID) error {
	if err := repo.db.
		WithContext(ctx).
		Model(&Message{}).
		Where("chat_id = ? AND receiver_id = ? AND seen = ?", chatId, receiverId, false).
		Update("seen", true).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to mark chat messages as seen",
			zap.String("chat_id", chatId.String()),
			zap.String("receiver_id", receiverId.String()),
			zap.Error(err))
		return err
	}

	return nil
}
