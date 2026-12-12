package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type WorkoutRepository interface {
	CreateWorkout(ctx context.Context, workout *entities.Workout) error
	// CreateWorkoutAndCompleteSession atomically creates the workout and marks
	// the given (already-mutated) scheduled session as completed, linking them.
	CreateWorkoutAndCompleteSession(ctx context.Context, workout *entities.Workout, session *entities.ScheduledSession) error
	BulkCreateWorkouts(ctx context.Context, workouts []*entities.Workout) error
	ExistsByUserAndStartTime(ctx context.Context, userId uuid.UUID, startTimes []time.Time) (map[time.Time]bool, error)
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Workout, error)
	GetWorkout(ctx context.Context, id uuid.UUID) (*entities.Workout, error)
	UpdateWorkout(ctx context.Context, workout *entities.Workout) error
	// DeleteWorkout deletes the workout row (a hard delete) and, in the same transaction,
	// reopens any scheduled session it completed (back to planned). Returns
	// the number of sessions reopened.
	DeleteWorkout(ctx context.Context, id uuid.UUID) (int, error)
	GetPaginated(ctx context.Context, userId uuid.UUID, page, pageSize int, search string, dateFrom, dateTo *time.Time) ([]entities.Workout, int64, error)
	GetLastByRoutineAndUser(ctx context.Context, routineId, userId uuid.UUID) (*entities.Workout, error)
}
