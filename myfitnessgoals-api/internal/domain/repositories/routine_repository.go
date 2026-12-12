package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type RoutineRepository interface {
	CreateRoutine(ctx context.Context, routine *entities.Routine) error
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error)
	GetRoutine(ctx context.Context, id uuid.UUID) (*entities.Routine, error)
	GetRoutines(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.Routine, error)
	UpdateRoutine(ctx context.Context, routine *entities.Routine) error
	DeleteRoutine(ctx context.Context, id uuid.UUID) error
	// GetRoutineCreatorId resolves the author of a routine even if it is soft-deleted.
	GetRoutineCreatorId(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	GetPaginated(ctx context.Context, userId uuid.UUID, userType string, page, pageSize int, search string, assigned *string, filterUserId *uuid.UUID, filterCreatedBy *uuid.UUID) ([]entities.Routine, int64, error)
	IsRoutineAssignedToClient(ctx context.Context, clientId, trainerId uuid.UUID, title string) (bool, error)
}
