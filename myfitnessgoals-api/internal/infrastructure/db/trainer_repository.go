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
)

type GormTrainerRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerRepository {
	return &GormTrainerRepository{db: db, logger: logger}
}

func (repo *GormTrainerRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool) ([]entities.Trainer, error) {

	var dbTrainers []Trainer

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "trainers").
		IsDeleted(isDeleted, "trainers")

	builder.db = builder.db.
		Joins("JOIN accounts ON accounts.id = trainers.id").
		Where("accounts.deleted_at IS NULL").
		Where("accounts.is_email_confirmed = ?", true)

	if err := builder.db.
		Order("trainers.updated_at ASC").
		Limit(chunk).
		Preload("Account").
		Preload("Account.AccountAssets").
		Find(&dbTrainers).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync trainers",
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	trainers := toTrainers(dbTrainers)

	return trainers, nil
}

func (repo *GormTrainerRepository) Create(ctx context.Context, trainer *entities.Trainer) error {
	dbTrainer := toDbTrainer(trainer)

	if err := repo.db.WithContext(ctx).Create(dbTrainer).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormTrainerRepository) Exists(ctx context.Context, trainerId uuid.UUID) (bool, error) {
	var count int64

	err := repo.db.WithContext(ctx).Model(&Trainer{}).Where("id = ?", trainerId).Count(&count).Error
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check trainer existence",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return false, err
	}

	return count > 0, nil
}

func (repo *GormTrainerRepository) GetByTrainerId(ctx context.Context, trainerId uuid.UUID) (*entities.Trainer, error) {
	dbTrainer := &Trainer{}

	err := repo.db.WithContext(ctx).Model(&Trainer{}).
		Where("trainers.id = ?", trainerId).
		Preload("Account").
		Preload("Account.AccountAssets").
		First(dbTrainer).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrTrainerNotFound,
				"trainer_not_found",
			).WithResourceID(trainerId)
		}
		repo.logger.ErrorContext(ctx, "Failed to get trainer by ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return nil, err
	}

	trainer := toTrainer(dbTrainer)

	return trainer, nil
}

// GetByIds batch-loads trainers by primary key with their account assets
// preloaded. Soft-deleted trainers are included so chat lists can still render
// a (possibly anonymized) name for a departed participant. The result order is
// not guaranteed; callers index by Id.
func (repo *GormTrainerRepository) GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.Trainer, error) {
	if len(ids) == 0 {
		return []entities.Trainer{}, nil
	}

	var dbTrainers []Trainer
	if err := repo.db.WithContext(ctx).
		Where("trainers.id IN ?", ids).
		Preload("Account").
		Preload("Account.AccountAssets").
		Find(&dbTrainers).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get trainers by IDs",
			zap.Int("count", len(ids)),
			zap.Error(err))
		return nil, err
	}

	return toTrainers(dbTrainers), nil
}

func (repo *GormTrainerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := repo.db.WithContext(ctx).Delete(&Trainer{Id: id}).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete trainer",
			zap.String("trainer_id", id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormTrainerRepository) GetPaginated(ctx context.Context, page, pageSize int, search, verificationStatus, subscriptionFilter string, includeInternal bool, sort string) ([]entities.Trainer, int64, error) {
	var dbTrainers []Trainer

	// Default ordering is unchanged (newest first). "last_active" orders by the account's
	// last_active_at via a correlated subquery so we avoid adding a JOIN to this shared
	// query (the public trainer browse uses the same method). The lookup is by accounts
	// PK, so it is cheap per row. "last_active_desc" flips it to most recently active
	// first. trainers.id breaks timestamp ties so pagination stays stable across pages.
	const lastActiveExpr = "(SELECT a.last_active_at FROM public.accounts a WHERE a.id = trainers.id)"
	// "featured" surfaces featured trainers first on the public browse list while
	// keeping the rest newest-first. Like lastActiveExpr, it uses a correlated
	// subquery rather than a JOIN so it doesn't introduce ambiguous column
	// references (id, deleted_at) into this shared query's WHERE clauses.
	// COALESCE maps trainers without a published profile (NULL) to false so they
	// sort after featured ones rather than NULLs-first; trainer_id is UNIQUE so
	// the subquery yields at most one row. trainers.id breaks ties for stable paging.
	const featuredExpr = "COALESCE((SELECT tp.is_featured FROM trainer_profiles tp WHERE tp.trainer_id = trainers.id AND tp.is_published = true AND tp.deleted_at IS NULL), false)"
	orderBy := "created_at DESC, trainers.id"
	switch sort {
	case "last_active":
		orderBy = lastActiveExpr + " ASC, trainers.id"
	case "last_active_desc":
		orderBy = lastActiveExpr + " DESC, trainers.id"
	case "featured":
		orderBy = featuredExpr + " DESC, trainers.created_at DESC, trainers.id"
	}

	isDeleted := false
	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		IsDeleted(&isDeleted, "")

	if !includeInternal {
		builder.db = builder.db.Where("trainers.is_internal = ?", false)
	}

	if search != "" {
		searchPattern := "%" + search + "%"
		builder.db = builder.db.Where("first_name ILIKE ? OR last_name ILIKE ?", searchPattern, searchPattern)
	}

	switch verificationStatus {
	case "verified":
		builder.db = builder.db.Where("id IN (SELECT id FROM public.accounts WHERE is_email_confirmed = true AND deleted_at IS NULL)")
	case "pending":
		builder.db = builder.db.Where("id IN (SELECT id FROM public.accounts WHERE is_email_confirmed = false AND deleted_at IS NULL)")
	}

	switch subscriptionFilter {
	case "active":
		builder.db = builder.db.Where("EXISTS (SELECT 1 FROM payment.subscriptions s WHERE s.user_id = trainers.id AND s.status IN ('active', 'trialing'))")
	case "inactive":
		builder.db = builder.db.Where("NOT EXISTS (SELECT 1 FROM payment.subscriptions s WHERE s.user_id = trainers.id AND s.status IN ('active', 'trialing'))")
	}
	paginationInfo, err := builder.GetPaginationInfo(&Trainer{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get pagination info for trainers",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	if err := builder.
		Paginate(page, pageSize).
		db.
		Preload("Account").
		Preload("Account.AccountAssets").
		Order(orderBy).
		Find(&dbTrainers).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get paginated trainers",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	trainers := toTrainers(dbTrainers)
	return trainers, paginationInfo.TotalItems, nil
}

func (repo *GormTrainerRepository) CountTotal(ctx context.Context) (int64, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&Trainer{}).Where("deleted_at IS NULL").Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count trainers", zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormTrainerRepository) CountCreatedSince(ctx context.Context, since time.Time) (int64, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&Trainer{}).
		Where("deleted_at IS NULL AND created_at >= ?", since).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count trainers created since", zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormTrainerRepository) Update(ctx context.Context, trainer *entities.Trainer) error {
	dbTrainer := toDbTrainer(trainer)

	if err := repo.db.WithContext(ctx).Model(&Trainer{}).Where("id = ?", dbTrainer.Id).
		Select("first_name", "last_name", "sex", "date_of_birth", "is_internal", "updated_at").
		Updates(dbTrainer).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update trainer",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormTrainerRepository) ListEligibleForActivationCampaign(ctx context.Context, accountAgeCutoff, lastNotifiedCutoff time.Time) ([]uuid.UUID, error) {
	var ids []uuid.UUID

	err := repo.db.WithContext(ctx).
		Table("trainers t").
		Select("t.id").
		Joins("LEFT JOIN trainer_profiles tp ON tp.trainer_id = t.id AND tp.deleted_at IS NULL AND tp.is_published = true").
		Joins("JOIN accounts a ON a.id = t.id").
		Where("t.deleted_at IS NULL").
		Where("t.is_internal = false").
		Where("a.fcm_token IS NOT NULL").
		Where("t.created_at <= ?", accountAgeCutoff).
		Where("tp.trainer_id IS NULL").
		Where("t.portfolio_activation_notified_at IS NULL OR t.portfolio_activation_notified_at <= ?", lastNotifiedCutoff).
		Pluck("t.id", &ids).Error

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list trainers eligible for activation campaign", zap.Error(err))
		return nil, err
	}

	if ids == nil {
		ids = []uuid.UUID{}
	}

	return ids, nil
}

func (repo *GormTrainerRepository) MarkActivationCampaignNotified(ctx context.Context, trainerIDs []uuid.UUID, notifiedAt time.Time) error {
	if err := repo.db.WithContext(ctx).
		Model(&Trainer{}).
		Where("id IN ?", trainerIDs).
		Update("portfolio_activation_notified_at", notifiedAt).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to mark trainers activation campaign notified",
			zap.Int("count", len(trainerIDs)),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerRepository) TouchInternalTrainersUpdatedAt(ctx context.Context, updatedAt time.Time) error {
	if err := repo.db.WithContext(ctx).
		Model(&Trainer{}).
		Where("is_internal = ? AND deleted_at IS NULL", true).
		Update("updated_at", updatedAt).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to touch internal trainers updated_at",
			zap.Time("updated_at", updatedAt),
			zap.Error(err))
		return err
	}

	return nil
}
