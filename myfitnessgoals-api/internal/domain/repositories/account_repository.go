package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

type FcmTokenInfo struct {
	Token          string
	DeviceLanguage string
}

type AccountRepository interface {
	Create(ctx context.Context, account *entities.Account) error
	GetAccountByEmail(ctx context.Context, email string) (*entities.Account, error)
	Update(ctx context.Context, account *entities.Account) error
	// UpdateLastActiveAt writes only the last_active_at column for an account. It does
	// NOT bump updated_at and sends no sync notification: last_active_at is surfaced
	// only on web admin/trainer dashboards, and bumping updated_at on every request
	// would cause account write amplification and a mobile sync storm.
	UpdateLastActiveAt(ctx context.Context, id uuid.UUID, at time.Time) error
	GetAccountById(ctx context.Context, id uuid.UUID) (*entities.Account, error)
	GetFcmTokensByIds(ctx context.Context, ids []uuid.UUID) ([]FcmTokenInfo, error)
	CreateAccountAsset(ctx context.Context, accountAsset *entities.AccountAsset) error
	GetAccountAssetById(ctx context.Context, id uuid.UUID) (*entities.AccountAsset, error)
	DeleteAccountAssetById(ctx context.Context, id uuid.UUID) error
	GetAccountAssetByType(ctx context.Context, accountId uuid.UUID, assetType string) (*entities.AccountAsset, error)
	GetAccountForUpdate(ctx context.Context, id uuid.UUID) (*entities.Account, error)
	Transaction(ctx context.Context, fn func(context.Context, AccountRepository) error) error
	TransactionWithClient(ctx context.Context, fn func(context.Context, AccountRepository, ClientRepository) error) error
	TransactionWithTrainer(ctx context.Context, fn func(context.Context, AccountRepository, TrainerRepository) error) error
	TransactionWithTrainerAndReferral(ctx context.Context, fn func(context.Context, AccountRepository, TrainerRepository, AffiliateRepository, ReferralRepository) error) error
	AnonymizeAccount(ctx context.Context, accountId uuid.UUID, accountType string) error
	CountTrainersWithFreeAccess(ctx context.Context) (int64, error)
	CountTrainersPendingVerification(ctx context.Context) (int64, error)
	CountTrainersVerifiedSince(ctx context.Context, since time.Time) (int64, error)
}
