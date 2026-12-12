package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// anonymizedEmail returns a unique placeholder email for a deleted account,
// preventing unique-index collisions across multiple deletions.
func anonymizedEmail(accountID uuid.UUID) string {
	return fmt.Sprintf("deleted-%s@deleted.local", accountID.String())
}

type GormCleanupRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewCleanupRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.CleanupRepository {
	return &GormCleanupRepository{db: db, logger: logger}
}

// chatColumnForAccountType returns the chat column that references the account.
func chatColumnForAccountType(accountType string) string {
	if accountType == entities.TrainerAccount {
		return "trainer_id"
	}
	return "client_id"
}

// contractColumnForAccountType returns the training_contracts column referencing the
// account being anonymized, and false for unrecognized account types.
func contractColumnForAccountType(accountType string) (string, bool) {
	switch accountType {
	case entities.ClientAccount:
		return "client_id", true
	case entities.TrainerAccount:
		return "trainer_id", true
	default:
		return "", false
	}
}

func (r *GormCleanupRepository) RunInTransaction(ctx context.Context, fn func(ctx context.Context, txRepo repositories.CleanupRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &GormCleanupRepository{db: tx, logger: r.logger}
		return fn(ctx, txRepo)
	})
}

func (r *GormCleanupRepository) GetChatPartnerIDs(ctx context.Context, accountID uuid.UUID, accountType string) (uuid.UUIDs, error) {
	col := chatColumnForAccountType(accountType)
	partnerCol := "client_id"
	if accountType == entities.ClientAccount {
		partnerCol = "trainer_id"
	}

	var ids uuid.UUIDs
	err := r.db.WithContext(ctx).
		Model(&Chat{}).
		Where(col+" = ?", accountID).
		Distinct(partnerCol).
		Pluck(partnerCol, &ids).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get chat partner IDs",
			zap.String("account_id", accountID.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get chat partner IDs: %w", err)
	}

	return ids, nil
}

func (r *GormCleanupRepository) GetMessageAssetURLsByAccountChats(ctx context.Context, accountID uuid.UUID, accountType string) ([]string, error) {
	col := chatColumnForAccountType(accountType)

	var urls []string
	err := r.db.WithContext(ctx).
		Table("message_assets").
		Select("message_assets.url").
		Joins("JOIN messages ON messages.id = message_assets.message_id").
		Joins("JOIN chats ON chats.id = messages.chat_id").
		Where("chats."+col+" = ?", accountID).
		Pluck("url", &urls).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get message asset URLs",
			zap.String("account_id", accountID.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get message asset URLs: %w", err)
	}

	return urls, nil
}

func (r *GormCleanupRepository) GetAccountAssetURLs(ctx context.Context, accountID uuid.UUID) ([]string, error) {
	var urls []string
	err := r.db.WithContext(ctx).
		Model(&AccountAsset{}).
		Where("account_id = ?", accountID).
		Pluck("url", &urls).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get account asset URLs",
			zap.String("account_id", accountID.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get account asset URLs: %w", err)
	}

	return urls, nil
}

func (r *GormCleanupRepository) HardDeleteMessagesByAccountChats(ctx context.Context, accountID uuid.UUID, accountType string) (int64, error) {
	col := chatColumnForAccountType(accountType)

	result := r.db.WithContext(ctx).Unscoped().
		Where("chat_id IN (SELECT id FROM chats WHERE "+col+" = ?)", accountID).
		Delete(&Message{})

	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to hard-delete messages",
			zap.String("account_id", accountID.String()),
			zap.Error(result.Error))
		return 0, fmt.Errorf("failed to hard-delete messages: %w", result.Error)
	}

	return result.RowsAffected, nil
}

func (r *GormCleanupRepository) HardDeleteChatsByAccount(ctx context.Context, accountID uuid.UUID, accountType string) (int64, error) {
	col := chatColumnForAccountType(accountType)

	result := r.db.WithContext(ctx).Unscoped().
		Where(col+" = ?", accountID).
		Delete(&Chat{})

	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to hard-delete chats",
			zap.String("account_id", accountID.String()),
			zap.Error(result.Error))
		return 0, fmt.Errorf("failed to hard-delete chats: %w", result.Error)
	}

	return result.RowsAffected, nil
}

func (r *GormCleanupRepository) HardDeleteAccountAssets(ctx context.Context, accountID uuid.UUID) (int64, error) {
	result := r.db.WithContext(ctx).Unscoped().
		Where("account_id = ?", accountID).
		Delete(&AccountAsset{})

	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to hard-delete account assets",
			zap.String("account_id", accountID.String()),
			zap.Error(result.Error))
		return 0, fmt.Errorf("failed to hard-delete account assets: %w", result.Error)
	}

	return result.RowsAffected, nil
}

// HardDeleteActivityByAccount removes every activity entry that concerns the
// account, both as the subject (their own feed) and as the actor (entries the
// account produced in other clients' feeds). activity_logs is an append-only
// audit copy, so erasure hard-deletes it rather than relying on anonymization.
func (r *GormCleanupRepository) HardDeleteActivityByAccount(ctx context.Context, accountID uuid.UUID) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("subject_user_id = ? OR actor_id = ?", accountID, accountID).
		Delete(&ActivityLog{})

	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to hard-delete activity logs",
			zap.String("account_id", accountID.String()),
			zap.Error(result.Error))
		return 0, fmt.Errorf("failed to hard-delete activity logs: %w", result.Error)
	}

	return result.RowsAffected, nil
}

func (r *GormCleanupRepository) CancelSubscriptionRecords(ctx context.Context, accountID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Table("payment.subscriptions").
		Where("user_id = ? AND status IN ?", accountID, []string{
			string(entities.SubscriptionStatusActive),
			string(entities.SubscriptionStatusTrialing),
		}).
		Updates(map[string]interface{}{
			"status":      string(entities.SubscriptionStatusCanceled),
			"canceled_at": gorm.Expr("NOW()"),
		})

	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to cancel subscription records",
			zap.String("account_id", accountID.String()),
			zap.Error(result.Error))
		return fmt.Errorf("failed to cancel subscription records: %w", result.Error)
	}

	return nil
}

// AnonymizeAccount soft-deletes and scrubs the account, its profile row
// (clients/trainers), and all active training_contracts linked to it. Must be
// called inside RunInTransaction — it issues three UPDATEs that need to commit
// or roll back together, and callers outside a transaction can leave partial
// state (account scrubbed but contracts still live, etc.).
func (r *GormCleanupRepository) AnonymizeAccount(ctx context.Context, accountID uuid.UUID, accountType string) error {
	accountResult := r.db.WithContext(ctx).Model(&Account{}).Where("id = ?", accountID).Updates(map[string]interface{}{
		"email":              anonymizedEmail(accountID),
		"password_hash":      "",
		"fcm_token":          nil,
		"fcm_token_time":     nil,
		"stripe_customer_id": nil,
		"deleted_at":         gorm.Expr("NOW()"),
	})
	if accountResult.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to anonymize account",
			zap.String("account_id", accountID.String()),
			zap.Error(accountResult.Error))
		return fmt.Errorf("failed to anonymize account: %w", accountResult.Error)
	}

	switch accountType {
	case entities.ClientAccount:
		clientResult := r.db.WithContext(ctx).Model(&Client{}).Where("id = ?", accountID).Updates(map[string]interface{}{
			"first_name":            entities.AnonymizedName(),
			"last_name":             entities.AnonymizedName(),
			"sex":                   "",
			"weight_in_grams":       0,
			"height_in_millimeters": 0,
			"date_of_birth":         gorm.Expr("'0001-01-01'"),
			"deleted_at":            gorm.Expr("NOW()"),
		})
		if clientResult.Error != nil {
			r.logger.ErrorContext(ctx, "Failed to anonymize client",
				zap.String("client_id", accountID.String()),
				zap.Error(clientResult.Error))
			return fmt.Errorf("failed to anonymize client: %w", clientResult.Error)
		}
	case entities.TrainerAccount:
		trainerResult := r.db.WithContext(ctx).Model(&Trainer{}).Where("id = ?", accountID).Updates(map[string]interface{}{
			"first_name":    entities.AnonymizedName(),
			"last_name":     entities.AnonymizedName(),
			"sex":           "",
			"date_of_birth": gorm.Expr("'0001-01-01'"),
			"deleted_at":    gorm.Expr("NOW()"),
		})
		if trainerResult.Error != nil {
			r.logger.ErrorContext(ctx, "Failed to anonymize trainer",
				zap.String("trainer_id", accountID.String()),
				zap.Error(trainerResult.Error))
			return fmt.Errorf("failed to anonymize trainer: %w", trainerResult.Error)
		}
	}

	if contractColumn, ok := contractColumnForAccountType(accountType); ok {
		contractResult := r.db.WithContext(ctx).
			Model(&TrainingContract{}).
			Where(contractColumn+" = ? AND deleted_at IS NULL", accountID).
			Update("deleted_at", gorm.Expr("NOW()"))
		if contractResult.Error != nil {
			r.logger.ErrorContext(ctx, "Failed to cascade soft-delete training contracts",
				zap.String("account_id", accountID.String()),
				zap.String("account_type", accountType),
				zap.Error(contractResult.Error))
			return fmt.Errorf("failed to cascade soft-delete training contracts: %w", contractResult.Error)
		}
	}

	return nil
}
