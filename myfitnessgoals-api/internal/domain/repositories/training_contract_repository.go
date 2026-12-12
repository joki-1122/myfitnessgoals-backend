package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type TrainingContractRepository interface {
	Create(ctx context.Context, contract *entities.TrainingContract) error
	SyncTrainerTrainingContracts(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.TrainingContract, error)
	SyncClientTrainingContracts(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, clientId uuid.UUID) ([]entities.TrainingContract, error)
	GetById(ctx context.Context, id uuid.UUID) (*entities.TrainingContract, error)
	Update(ctx context.Context, contract *entities.TrainingContract) error
	GetPaginated(ctx context.Context, userId uuid.UUID, userType string, page, pageSize int, search, status string) ([]entities.TrainingContract, int64, error)
	ExistsByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error)
	HasActiveContract(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error)
	GetExpiredActiveContracts(ctx context.Context) ([]entities.TrainingContract, error)
	CountActiveByTrainerID(ctx context.Context, trainerId uuid.UUID) (int, error)
	// GetOpenRenewal returns the renewal of the contract that is pending or
	// scheduled, or nil when there is none.
	GetOpenRenewal(ctx context.Context, contractId uuid.UUID) (*entities.TrainingContract, error)
	// GetOpenRenewals returns the pending or scheduled renewals of the given
	// contracts, keyed by the id of the contract each one continues.
	GetOpenRenewals(ctx context.Context, contractIds []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error)
	// UpdateAll saves several contracts in one transaction (a renewal taking
	// over, or ending a contract together with its scheduled renewal).
	UpdateAll(ctx context.Context, contracts ...*entities.TrainingContract) error
}
