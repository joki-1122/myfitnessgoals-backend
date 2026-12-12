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
	"gorm.io/gorm/clause"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

type GormAccountRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewAccountRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.AccountRepository {
	return &GormAccountRepository{db: db, logger: logger}
}

// NewEmailConfirmationRepository returns the account repository's email
// confirmation queries (#355).
func NewEmailConfirmationRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.EmailConfirmationRepository {
	return &GormAccountRepository{db: db, logger: logger}
}

func (repo *GormAccountRepository) GetAccountByEmail(ctx context.Context, email string) (*entities.Account, error) {
	dbAccount := Account{}
	normalizedEmail := valueobjects.NormalizeEmail(email)

	result := repo.db.WithContext(ctx).Where("LOWER(email) = ?", normalizedEmail).First(&dbAccount)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "user_not_found")
	}

	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to get account by email",
			zap.String("email", normalizedEmail),
			zap.Error(result.Error))
		return nil, fmt.Errorf("database error while fetching account: %w", result.Error)
	}

	account := toAccount(&dbAccount)
	return account, nil
}

func (repo *GormAccountRepository) Update(ctx context.Context, account *entities.Account) error {
	dbAccount := toDbAccount(account)

	// Use Select to explicitly include nullable fields that GORM would otherwise ignore
	result := repo.db.WithContext(ctx).Model(&dbAccount).
		Select("*").
		Updates(dbAccount)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to update account",
			zap.String("account_id", account.Id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}

// UpdateLastActiveAt writes only the last_active_at column. UpdateColumn bypasses GORM
// hooks and autoUpdateTime, so updated_at stays untouched and the write triggers no
// account-sync churn. See AccountRepository for the rationale.
func (repo *GormAccountRepository) UpdateLastActiveAt(ctx context.Context, id uuid.UUID, at time.Time) error {
	result := repo.db.WithContext(ctx).Model(&Account{}).
		Where("id = ?", id).
		UpdateColumn("last_active_at", at.UTC())
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to update last_active_at",
			zap.String("account_id", id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}

func (repo *GormAccountRepository) GetAccountById(ctx context.Context, id uuid.UUID) (*entities.Account, error) {
	dbAccount := Account{}

	result := repo.db.WithContext(ctx).Where(&Account{Id: id}).First(&dbAccount)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, apperrors.NewNotFoundError(
			apperrors.ErrAccountNotFound,
			"account_not_found",
		).WithResourceID(id)
	}

	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to get account by ID",
			zap.String("account_id", id.String()),
			zap.Error(result.Error))
		return nil, fmt.Errorf("database error while fetching account: %w", result.Error)
	}

	account := toAccount(&dbAccount)
	return account, nil
}

func (repo *GormAccountRepository) GetFcmTokensByIds(ctx context.Context, ids []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	type tokenResult struct {
		FcmToken       string
		DeviceLanguage string
	}

	var tokens []tokenResult

	result := repo.db.WithContext(ctx).Model(&Account{}).
		Select("COALESCE(fcm_token, '') AS fcm_token, COALESCE(device_language, 'en') AS device_language").
		Where("id IN (?)", ids).
		Find(&tokens)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("unable to find fcm tokens")
	}

	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to get FCM tokens",
			zap.Int("account_count", len(ids)),
			zap.Error(result.Error))
		return nil, fmt.Errorf("database error while fetching fcm tokens: %w", result.Error)
	}

	var fcmTokenInfos []repositories.FcmTokenInfo

	for _, token := range tokens {
		if token.FcmToken != "" {
			fcmTokenInfos = append(fcmTokenInfos, repositories.FcmTokenInfo{
				Token:          token.FcmToken,
				DeviceLanguage: token.DeviceLanguage,
			})
		}
	}

	return fcmTokenInfos, nil
}

func (repo *GormAccountRepository) GetActiveAccountIDs(ctx context.Context) (uuid.UUIDs, error) {
	var ids uuid.UUIDs
	if err := repo.db.WithContext(ctx).
		Model(&Account{}).
		Where("deleted_at IS NULL").
		Pluck("id", &ids).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get active account IDs", zap.Error(err))
		return nil, err
	}

	return ids, nil
}

func (repo *GormAccountRepository) Create(ctx context.Context, account *entities.Account) error {
	dbAccount := toDbAccount(account)

	if err := repo.db.WithContext(ctx).Create(dbAccount).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create account",
			zap.String("account_id", account.Id.String()),
			zap.String("email", string(account.Email)),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormAccountRepository) CreateAccountAsset(ctx context.Context, accountAsset *entities.AccountAsset) error {
	dbAccountAsset := toDbAccountAsset(accountAsset)

	if err := repo.db.WithContext(ctx).Create(dbAccountAsset).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create account asset",
			zap.String("asset_id", accountAsset.Id.String()),
			zap.String("account_id", accountAsset.AccountId.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormAccountRepository) GetAccountAssetById(ctx context.Context, id uuid.UUID) (*entities.AccountAsset, error) {
	dbAccountAsset := AccountAsset{}

	result := repo.db.WithContext(ctx).Where(&AccountAsset{Id: id}).First(&dbAccountAsset)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "asset_not_found")
	}

	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to get account asset by ID",
			zap.String("asset_id", id.String()),
			zap.Error(result.Error))
		return nil, fmt.Errorf("database error while fetching account asset: %w", result.Error)
	}

	accountAsset := toAccountAsset(&dbAccountAsset)
	return &accountAsset, nil
}

func (repo *GormAccountRepository) DeleteAccountAssetById(ctx context.Context, id uuid.UUID) error {
	dbAccountAsset := AccountAsset{}

	result := repo.db.WithContext(ctx).Where(&AccountAsset{Id: id}).Delete(&dbAccountAsset)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete account asset",
			zap.String("asset_id", id.String()),
			zap.Error(result.Error))
		return fmt.Errorf("database error while deleting account asset: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "asset_not_found")
	}

	return nil
}

func (repo *GormAccountRepository) GetAccountAssetByType(ctx context.Context, accountId uuid.UUID, assetType string) (*entities.AccountAsset, error) {
	dbAccountAsset := AccountAsset{}

	result := repo.db.WithContext(ctx).Where(&AccountAsset{AccountId: accountId, Type: assetType}).First(&dbAccountAsset)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to get account asset by type",
			zap.String("account_id", accountId.String()),
			zap.String("asset_type", assetType),
			zap.Error(result.Error))
		return nil, fmt.Errorf("database error while fetching account asset: %w", result.Error)
	}
	accountAsset := toAccountAsset(&dbAccountAsset)
	return &accountAsset, nil
}

func (repo *GormAccountRepository) GetAccountForUpdate(ctx context.Context, id uuid.UUID) (*entities.Account, error) {
	var acc entities.Account
	if err := repo.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&acc).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get account for update",
			zap.String("account_id", id.String()),
			zap.Error(err))
		return nil, err
	}
	return &acc, nil
}

func (repo *GormAccountRepository) Transaction(ctx context.Context, fn func(context.Context, repositories.AccountRepository) error) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &GormAccountRepository{db: tx, logger: repo.logger}
		return fn(ctx, txRepo)
	})
}

func (repo *GormAccountRepository) TransactionWithClient(ctx context.Context, fn func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txAccountRepo := &GormAccountRepository{db: tx, logger: repo.logger}
		txClientRepo := &GormClientRepository{db: tx}
		return fn(ctx, txAccountRepo, txClientRepo)
	})
}

func (repo *GormAccountRepository) TransactionWithTrainer(ctx context.Context, fn func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txAccountRepo := &GormAccountRepository{db: tx, logger: repo.logger}
		txTrainerRepo := &GormTrainerRepository{db: tx, logger: repo.logger}
		return fn(ctx, txAccountRepo, txTrainerRepo)
	})
}

func (repo *GormAccountRepository) TransactionWithTrainerAndReferral(ctx context.Context, fn func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txAccountRepo := &GormAccountRepository{db: tx, logger: repo.logger}
		txTrainerRepo := &GormTrainerRepository{db: tx, logger: repo.logger}
		txAffiliateRepo := &gormAffiliateRepository{db: tx, logger: repo.logger}
		txReferralRepo := &gormReferralRepository{db: tx, logger: repo.logger}
		return fn(ctx, txAccountRepo, txTrainerRepo, txAffiliateRepo, txReferralRepo)
	})
}

func (repo *GormAccountRepository) AnonymizeAccount(ctx context.Context, accountId uuid.UUID, accountType string) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		accountResult := tx.Model(&Account{}).Where("id = ?", accountId).Updates(map[string]interface{}{
			"email":                       anonymizedEmail(accountId),
			"password_hash":               "",
			"fcm_token":                   nil,
			"fcm_token_time":              nil,
			"stripe_customer_id":          nil,
			"health_data_consent_at":      nil,
			"health_data_consent_version": nil,
			"deleted_at":                  gorm.Expr("NOW()"),
		})
		if accountResult.Error != nil {
			repo.logger.ErrorContext(ctx, "Failed to anonymize account",
				zap.String("account_id", accountId.String()),
				zap.Error(accountResult.Error))
			return fmt.Errorf("failed to anonymize account: %w", accountResult.Error)
		}

		switch accountType {
		case entities.ClientAccount:
			clientResult := tx.Model(&Client{}).Where("id = ?", accountId).Updates(map[string]interface{}{
				"first_name":            entities.AnonymizedName(),
				"last_name":             entities.AnonymizedName(),
				"sex":                   "",
				"weight_in_grams":       0,
				"height_in_millimeters": 0,
				"date_of_birth":         gorm.Expr("'0001-01-01'"),
				"deleted_at":            gorm.Expr("NOW()"),
			})
			if clientResult.Error != nil {
				repo.logger.ErrorContext(ctx, "Failed to anonymize client",
					zap.String("client_id", accountId.String()),
					zap.Error(clientResult.Error))
				return fmt.Errorf("failed to anonymize client: %w", clientResult.Error)
			}
		case entities.TrainerAccount:
			trainerResult := tx.Model(&Trainer{}).Where("id = ?", accountId).Updates(map[string]interface{}{
				"first_name":    entities.AnonymizedName(),
				"last_name":     entities.AnonymizedName(),
				"sex":           "",
				"date_of_birth": gorm.Expr("'0001-01-01'"),
				"deleted_at":    gorm.Expr("NOW()"),
			})
			if trainerResult.Error != nil {
				repo.logger.ErrorContext(ctx, "Failed to anonymize trainer",
					zap.String("trainer_id", accountId.String()),
					zap.Error(trainerResult.Error))
				return fmt.Errorf("failed to anonymize trainer: %w", trainerResult.Error)
			}
		}

		repo.logger.InfoContext(ctx, "Account anonymized successfully",
			zap.String("account_id", accountId.String()),
			zap.String("account_type", accountType))

		return nil
	})
}

func (repo *GormAccountRepository) CountTrainersWithFreeAccess(ctx context.Context) (int64, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&Account{}).
		Where("type = ? AND has_free_access = true AND deleted_at IS NULL", entities.TrainerAccount).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count trainers with free access", zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormAccountRepository) CountTrainersPendingVerification(ctx context.Context) (int64, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&Account{}).
		Where("type = ? AND is_email_confirmed = false AND deleted_at IS NULL", entities.TrainerAccount).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count trainers pending verification", zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormAccountRepository) CountTrainersVerifiedSince(ctx context.Context, since time.Time) (int64, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&Account{}).
		Where("type = ? AND is_email_confirmed = true AND created_at >= ? AND deleted_at IS NULL", entities.TrainerAccount, since).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count trainers verified since", zap.Error(err))
		return 0, err
	}
	return count, nil
}

var _ repositories.EmailConfirmationRepository = (*GormAccountRepository)(nil)

func (repo *GormAccountRepository) ListUnconfirmedForReminder(ctx context.Context, createdAfter, createdBefore, sentBefore time.Time, remindersSent, limit int) ([]entities.Account, error) {
	var dbAccounts []Account
	if err := repo.db.WithContext(ctx).
		Where("is_email_confirmed = false AND deleted_at IS NULL").
		Where("created_at >= ? AND created_at < ? AND confirmation_reminders_sent = ?", createdAfter, createdBefore, remindersSent).
		Where("confirmation_email_sent_at IS NULL OR confirmation_email_sent_at < ?", sentBefore).
		Order("created_at ASC").
		Limit(limit).
		Find(&dbAccounts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list unconfirmed accounts for reminder",
			zap.Int("reminders_sent", remindersSent),
			zap.Error(err))
		return nil, err
	}
	return toAccountList(dbAccounts), nil
}

func (repo *GormAccountRepository) MarkConfirmationReminderSent(ctx context.Context, account *entities.Account, reminder int, sentAt time.Time) error {
	if err := repo.db.WithContext(ctx).Model(&Account{}).
		Where("id = ?", account.Id).
		UpdateColumns(map[string]interface{}{
			"confirmation_reminders_sent": reminder,
			"confirmation_email_sent_at":  sentAt,
		}).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to mark confirmation reminder sent",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormAccountRepository) ListAbandonedUnconfirmed(ctx context.Context, createdBefore, inactiveSince time.Time, limit int) ([]entities.Account, error) {
	var dbAccounts []Account
	if err := repo.db.WithContext(ctx).
		Where("is_email_confirmed = false AND deleted_at IS NULL").
		Where("created_at < ? AND last_active_at < ?", createdBefore, inactiveSince).
		Order("created_at ASC").
		Limit(limit).
		Find(&dbAccounts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list abandoned unconfirmed accounts", zap.Error(err))
		return nil, err
	}
	return toAccountList(dbAccounts), nil
}

func toAccountList(dbAccounts []Account) []entities.Account {
	result := make([]entities.Account, 0, len(dbAccounts))
	for i := range dbAccounts {
		result = append(result, *toAccount(&dbAccounts[i]))
	}
	return result
}
