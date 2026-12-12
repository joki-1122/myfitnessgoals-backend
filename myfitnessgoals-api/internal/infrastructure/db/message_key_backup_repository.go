package db

import (
	"context"
	stderrors "errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type GormMessageKeyBackupRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewMessageKeyBackupRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.MessageKeyBackupRepository {
	return &GormMessageKeyBackupRepository{
		db:     db,
		logger: logger,
	}
}

func (repo *GormMessageKeyBackupRepository) Save(ctx context.Context, backup *entities.MessageKeyBackup) error {
	dbBackup := toDBMessageKeyBackup(backup)

	if err := repo.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "account_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"wrapped_key":        dbBackup.WrappedKey,
				"wrapping_algorithm": dbBackup.WrappingAlgorithm,
				"key_version":        dbBackup.KeyVersion,
				"updated_at":         gorm.Expr("NOW()"),
			}),
		}).
		Create(&dbBackup).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to save message key backup",
			zap.String("account_id", backup.AccountId.String()),
			zap.Int("key_version", backup.KeyVersion),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormMessageKeyBackupRepository) GetByAccountID(ctx context.Context, accountId uuid.UUID) (*entities.MessageKeyBackup, error) {
	var dbBackup MessageKeyBackup

	if err := repo.db.WithContext(ctx).
		Where("account_id = ?", accountId).
		First(&dbBackup).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrMessageKeyBackupNotFound,
				"message_key_backup_not_found",
			).WithUserID(accountId)
		}

		repo.logger.ErrorContext(ctx, "Failed to get message key backup",
			zap.String("account_id", accountId.String()),
			zap.Error(err))
		return nil, fmt.Errorf("database error while fetching message key backup: %w", err)
	}

	return toEntityMessageKeyBackup(&dbBackup), nil
}
