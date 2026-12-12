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

type GormTrainingContractRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainingContractRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.TrainingContractRepository {
	return &GormTrainingContractRepository{db: db, logger: logger}
}

func (repo *GormTrainingContractRepository) SyncTrainerTrainingContracts(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	trainerId uuid.UUID) ([]entities.TrainingContract, error) {
	var dbContracts []TrainingContract

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "training_contracts").
		IsDeleted(isDeleted, "training_contracts")

	builder.db = builder.db.
		Joins("JOIN clients ON clients.id = training_contracts.client_id AND clients.deleted_at IS NULL").
		Joins("JOIN accounts AS client_accounts ON client_accounts.id = clients.id").
		Where("training_contracts.trainer_id = ?", trainerId).
		Where("client_accounts.deleted_at IS NULL")

	if err := builder.db.
		Order("training_contracts.updated_at ASC").
		Limit(chunk).
		Preload("Client.Account.AccountAssets").
		Preload("Trainer.Account.AccountAssets").
		Find(&dbContracts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync trainer training contracts",
			zap.String("trainer_id", trainerId.String()),
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	contracts := toTrainingContracts(dbContracts)
	return contracts, nil
}

func (repo *GormTrainingContractRepository) SyncClientTrainingContracts(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	clientId uuid.UUID) ([]entities.TrainingContract, error) {
	var dbContracts []TrainingContract

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "training_contracts").
		IsDeleted(isDeleted, "training_contracts")

	builder.db = builder.db.
		Joins("JOIN trainers ON trainers.id = training_contracts.trainer_id AND trainers.deleted_at IS NULL").
		Joins("JOIN accounts AS trainer_accounts ON trainer_accounts.id = trainers.id").
		Where("training_contracts.client_id = ?", clientId).
		Where("trainer_accounts.deleted_at IS NULL")

	if err := builder.db.
		Order("training_contracts.updated_at ASC").
		Limit(chunk).
		Preload("Client.Account.AccountAssets").
		Preload("Trainer.Account.AccountAssets").
		Find(&dbContracts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync client training contracts",
			zap.String("client_id", clientId.String()),
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	contracts := toTrainingContracts(dbContracts)
	return contracts, nil
}

func (repo *GormTrainingContractRepository) Create(ctx context.Context, contract *entities.TrainingContract) error {
	dbContract := toDbTrainingContract(contract)

	if err := repo.db.WithContext(ctx).Create(dbContract).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create training contract",
			zap.String("contract_id", contract.Id.String()),
			zap.String("trainer_id", contract.TrainerId.String()),
			zap.String("client_id", contract.ClientId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainingContractRepository) Update(ctx context.Context, contract *entities.TrainingContract) error {
	dbContract := toDbTrainingContract(contract)
	if err := repo.db.WithContext(ctx).Save(dbContract).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update training contract",
			zap.String("contract_id", contract.Id.String()),
			zap.String("status", string(contract.ContractStatus)),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainingContractRepository) GetById(ctx context.Context, id uuid.UUID) (*entities.TrainingContract, error) {
	dbContract := &TrainingContract{}

	if err := repo.db.WithContext(ctx).
		Preload("Client.Account.AccountAssets").
		Preload("Trainer.Account.AccountAssets").
		Where(&TrainingContract{Id: id}).First(dbContract).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrContractNotFound,
				"training_contract_not_found",
			).WithResourceID(id)
		}
		repo.logger.ErrorContext(ctx, "Failed to get training contract by ID",
			zap.String("contract_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	contract := toTrainingContract(dbContract)
	return &contract, nil
}

func (repo *GormTrainingContractRepository) GetPaginated(
	ctx context.Context,
	userId uuid.UUID,
	userType string,
	page, pageSize int,
	search, status string) ([]entities.TrainingContract, int64, error) {

	var dbContracts []TrainingContract

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	// Filter by user type and ID, and exclude contracts whose counterparty has been soft-deleted
	if userType == "trainer" {
		builder.db = builder.db.
			Where("trainer_id = ?", userId).
			Joins("JOIN clients ON clients.id = training_contracts.client_id AND clients.deleted_at IS NULL")
	} else {
		builder.db = builder.db.
			Where("client_id = ?", userId).
			Joins("JOIN trainers ON trainers.id = training_contracts.trainer_id AND trainers.deleted_at IS NULL")
	}

	// Only show non-deleted contracts. Qualify with table name because the JOIN above
	// brings clients.deleted_at / trainers.deleted_at into scope.
	isDeleted := false
	builder.IsDeleted(&isDeleted, "training_contracts")

	// Apply status filter if provided
	if status != "" {
		builder.db = builder.db.Where("contract_status = ?", status)
	}

	// Apply search filter if provided (reuses the join added above)
	if search != "" {
		searchPattern := "%" + search + "%"
		if userType == "trainer" {
			builder.db = builder.db.Where(
				"clients.first_name ILIKE ? OR clients.last_name ILIKE ? OR training_contracts.contract_status ILIKE ?",
				searchPattern, searchPattern, searchPattern)
		} else {
			builder.db = builder.db.Where(
				"trainers.first_name ILIKE ? OR trainers.last_name ILIKE ? OR training_contracts.contract_status ILIKE ?",
				searchPattern, searchPattern, searchPattern)
		}
	}

	// Get total count before pagination
	paginationInfo, err := builder.GetPaginationInfo(&TrainingContract{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get pagination info for training contracts",
			zap.String("user_id", userId.String()),
			zap.String("user_type", userType),
			zap.Error(err))
		return nil, 0, err
	}

	// Apply pagination and ordering
	if err := builder.
		Paginate(page, pageSize).
		db.
		Preload("Client.Account.AccountAssets").
		Preload("Trainer.Account.AccountAssets").
		Order("created_at DESC").
		Find(&dbContracts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get paginated training contracts",
			zap.String("user_id", userId.String()),
			zap.String("user_type", userType),
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	contracts := toTrainingContracts(dbContracts)
	return contracts, paginationInfo.TotalItems, nil
}

func (repo *GormTrainingContractRepository) ExistsByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error) {
	var count int64
	if err := repo.db.WithContext(ctx).
		Model(&TrainingContract{}).
		Where("client_id = ? AND trainer_id = ?", clientId, trainerId).
		Where("contract_status IN (?, ?, ?)", "pending", "active", "scheduled").
		Where("deleted_at IS NULL").
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check existing contract",
			zap.String("client_id", clientId.String()),
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

func (repo *GormTrainingContractRepository) HasActiveContract(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error) {
	var count int64
	if err := repo.db.WithContext(ctx).
		Model(&TrainingContract{}).
		Where("client_id = ? AND trainer_id = ?", clientId, trainerId).
		Where("contract_status = ?", "active").
		Where("deleted_at IS NULL").
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check active contract",
			zap.String("client_id", clientId.String()),
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

func (r *GormTrainingContractRepository) CountActiveByTrainerID(ctx context.Context, trainerId uuid.UUID) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&TrainingContract{}).
		Where("trainer_id = ? AND contract_status = ? AND deleted_at IS NULL", trainerId, "active").
		Count(&count).Error
	return int(count), err
}

func (repo *GormTrainingContractRepository) GetExpiredActiveContracts(ctx context.Context) ([]entities.TrainingContract, error) {
	var dbContracts []TrainingContract

	if err := repo.db.WithContext(ctx).
		Where("contract_status = ?", "active").
		Where("end_date < NOW()").
		Where("deleted_at IS NULL").
		Preload("Client.Account.AccountAssets").
		Preload("Trainer.Account.AccountAssets").
		Find(&dbContracts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to query expired active contracts",
			zap.Error(err))
		return nil, err
	}

	contracts := toTrainingContracts(dbContracts)
	return contracts, nil
}

// openRenewalStatuses are the states of a renewal that still has to start:
// waiting for an answer, or accepted and waiting for the current term to end.
var openRenewalStatuses = []string{"pending", "scheduled"}

func (repo *GormTrainingContractRepository) GetOpenRenewal(ctx context.Context, contractId uuid.UUID) (*entities.TrainingContract, error) {
	var dbContracts []TrainingContract
	if err := repo.db.WithContext(ctx).
		Where("renewed_from_id = ? AND contract_status IN ? AND deleted_at IS NULL", contractId, openRenewalStatuses).
		Preload("Client.Account.AccountAssets").
		Preload("Trainer.Account.AccountAssets").
		Limit(1).
		Find(&dbContracts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get open contract renewal",
			zap.String("contract_id", contractId.String()),
			zap.Error(err))
		return nil, err
	}
	if len(dbContracts) == 0 {
		return nil, nil
	}
	renewal := toTrainingContract(&dbContracts[0])
	return &renewal, nil
}

func (repo *GormTrainingContractRepository) GetOpenRenewals(ctx context.Context, contractIds []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	renewals := make(map[uuid.UUID]entities.TrainingContract)
	if len(contractIds) == 0 {
		return renewals, nil
	}

	var dbContracts []TrainingContract
	if err := repo.db.WithContext(ctx).
		Where("renewed_from_id IN ? AND contract_status IN ? AND deleted_at IS NULL", contractIds, openRenewalStatuses).
		Find(&dbContracts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get open contract renewals",
			zap.Int("contract_count", len(contractIds)),
			zap.Error(err))
		return nil, err
	}

	for i := range dbContracts {
		renewal := toTrainingContract(&dbContracts[i])
		if renewal.RenewedFromId != nil {
			renewals[*renewal.RenewedFromId] = renewal
		}
	}
	return renewals, nil
}

func (repo *GormTrainingContractRepository) UpdateAll(ctx context.Context, contracts ...*entities.TrainingContract) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, contract := range contracts {
			if err := tx.Save(toDbTrainingContract(contract)).Error; err != nil {
				repo.logger.ErrorContext(ctx, "Failed to update training contract in transaction",
					zap.String("contract_id", contract.Id.String()),
					zap.String("status", string(contract.ContractStatus)),
					zap.Error(err))
				return err
			}
		}
		return nil
	})
}
