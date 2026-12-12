package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

type routineSyncRepoStub struct {
	repositories.RoutineRepository
	syncFunc func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error)
}

func (r *routineSyncRepoStub) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error) {
	return r.syncFunc(ctx, updatedAt, chunk, isDeleted, userId, userType)
}

type exerciseSyncRepoStub struct {
	repositories.ExerciseRepository
	syncFunc func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error)
}

func (e *exerciseSyncRepoStub) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error) {
	return e.syncFunc(ctx, updatedAt, chunk, isDeleted, userId, userType)
}

func TestSyncScoping_TrainerRoutineSync(t *testing.T) {
	trainerID := uuid.New()

	routineRepo := &routineSyncRepoStub{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error) {
			assert.Equal(t, trainerID, userId)
			assert.Equal(t, "trainer", userType)
			return []entities.Routine{}, nil
		},
	}

	svc := &SyncService{
		routineRepo: routineRepo,
		currentUserService: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
	}

	_, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{Chunk: 50})
	require.NoError(t, err)
}

func TestSyncScoping_TrainerExerciseSync(t *testing.T) {
	trainerID := uuid.New()

	exerciseRepo := &exerciseSyncRepoStub{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error) {
			assert.Equal(t, trainerID, userId)
			assert.Equal(t, "trainer", userType)
			return []entities.Exercise{}, nil
		},
	}

	svc := &SyncService{
		exerciseRepo: exerciseRepo,
		currentUserService: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
	}

	_, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{Chunk: 50})
	require.NoError(t, err)
}
