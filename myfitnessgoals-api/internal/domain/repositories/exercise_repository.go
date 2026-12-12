package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ExerciseRepository interface {
	CreateExercise(ctx context.Context, exercise *entities.Exercise) error
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error)
	GetExercise(ctx context.Context, id uuid.UUID) (*entities.Exercise, error)
	UpdateExercise(ctx context.Context, exercise *entities.Exercise) error
	DeleteExercise(ctx context.Context, id uuid.UUID) error
}
