package services

import (
	"context"
	"errors"
	"testing"

	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clientUser(id uuid.UUID) *shared.CurrentUser {
	return &shared.CurrentUser{Id: id, Type: entities.ClientAccount}
}

func TestProgramService_ListClientAssignments(t *testing.T) {
	client, trainer := uuid.New(), uuid.New()
	programA, programB := uuid.New(), uuid.New()

	assignments := func() []entities.ProgramAssignment {
		return []entities.ProgramAssignment{
			{Id: uuid.New(), ProgramId: programA, ClientId: client, TrainerId: trainer, Status: entities.ProgramAssignmentActive},
			{Id: uuid.New(), ProgramId: programB, ClientId: client, TrainerId: trainer, Status: entities.ProgramAssignmentCancelled},
		}
	}

	t.Run("trainer sees only their own assignments for the client", func(t *testing.T) {
		items := assignments()
		repo := &programRepoStub{
			listAssignmentsResult: items,
			listAssignmentsTotal:  12,
			trainingMaxesByAssignment: map[uuid.UUID][]entities.TrainingMax{
				items[0].Id: {{RoutineId: uuid.New(), ExerciseTemplateId: uuid.New(), LoadInGrams: 80000}},
			},
		}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		res, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.NoError(t, err)

		assert.Equal(t, client, repo.listAssignmentsClientId)
		require.NotNil(t, repo.listAssignmentsTrainerId, "a trainer must never see another trainer's assignments")
		assert.Equal(t, trainer, *repo.listAssignmentsTrainerId)

		require.Len(t, res.Items, 2)
		assert.Equal(t, int64(12), res.TotalItems)
		assert.Equal(t, 2, res.TotalPages)
		assert.Len(t, res.Items[0].TrainingMaxes, 1)
		assert.Empty(t, res.Items[1].TrainingMaxes)
	})

	t.Run("each item carries its program's title and duration from one batched lookup", func(t *testing.T) {
		repo := &programRepoStub{
			listAssignmentsResult: assignments(),
			listAssignmentsTotal:  2,
			programSummaries: map[uuid.UUID]repositories.ProgramSummary{
				programA: {Title: "Strength block", DurationWeeks: 8},
				// programB missing: the program row is gone, the item still lists.
			},
		}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		res, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.NoError(t, err)

		assert.ElementsMatch(t, []uuid.UUID{programA, programB}, repo.programSummaryArgs)
		require.Len(t, res.Items, 2)
		assert.Equal(t, "Strength block", res.Items[0].ProgramTitle)
		assert.Equal(t, 8, res.Items[0].ProgramDurationWeeks)
		assert.Empty(t, res.Items[1].ProgramTitle)
		assert.Zero(t, res.Items[1].ProgramDurationWeeks)
	})

	t.Run("program summary lookup error propagates", func(t *testing.T) {
		repo := &programRepoStub{listAssignmentsResult: assignments(), programSummaryErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})
		_, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.Error(t, err)
	})

	t.Run("client lists their own assignments from every trainer", func(t *testing.T) {
		repo := &programRepoStub{listAssignmentsResult: assignments(), listAssignmentsTotal: 2}
		svc := newProgramSvc(repo, &currentUserStub{user: clientUser(client)})

		res, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.NoError(t, err)
		assert.Nil(t, repo.listAssignmentsTrainerId)
		assert.Len(t, res.Items, 2)
	})

	t.Run("client cannot list another client's assignments", func(t *testing.T) {
		repo := &programRepoStub{}
		svc := newProgramSvc(repo, &currentUserStub{user: clientUser(uuid.New())})

		_, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, 403, appErr.HTTPStatus)
		assert.Equal(t, uuid.Nil, repo.listAssignmentsClientId, "repo must not be queried")
	})

	t.Run("current user error propagates", func(t *testing.T) {
		svc := newProgramSvc(&programRepoStub{}, &currentUserStub{getErr: errors.New("no user")})
		_, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.Error(t, err)
	})

	t.Run("repo list error propagates", func(t *testing.T) {
		repo := &programRepoStub{listAssignmentsErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})
		_, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.Error(t, err)
	})

	t.Run("training max lookup error propagates", func(t *testing.T) {
		repo := &programRepoStub{listAssignmentsResult: assignments(), getTrainingMaxesForAssignErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})
		_, err := svc.ListClientAssignments(context.Background(), client, 1, 10)
		require.Error(t, err)
	})
}

func TestProgramService_CancelAssignment(t *testing.T) {
	client, trainer, other := uuid.New(), uuid.New(), uuid.New()

	setup := func(status entities.ProgramAssignmentStatus) (*programRepoStub, *entities.ProgramAssignment, *routineNotifStub) {
		assignment := &entities.ProgramAssignment{Id: uuid.New(), ClientId: client, TrainerId: trainer, Status: status}
		return &programRepoStub{assignmentResult: assignment, cancelRemoved: 4}, assignment, &routineNotifStub{}
	}
	svcFor := func(repo *programRepoStub, notif *routineNotifStub, user *shared.CurrentUser) *ProgramService {
		return NewProgramService(repo, nil, nil, notif, noopActivityRecorder{}, &noopDashboardCache{}, &currentUserStub{user: user}, &testLogger{})
	}

	t.Run("trainer cancels an active assignment and both sides are synced", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		svc := svcFor(repo, notif, trainerUser(trainer))

		dto, err := svc.CancelAssignment(context.Background(), assignment.Id)
		require.NoError(t, err)

		assert.Equal(t, string(entities.ProgramAssignmentCancelled), dto.Status)
		require.NotNil(t, repo.cancelledAssignment)
		assert.Equal(t, entities.ProgramAssignmentCancelled, repo.cancelledAssignment.Status)
		assert.True(t, notif.silentSyncCalled)
		assert.ElementsMatch(t, uuid.UUIDs{trainer, client}, notif.silentSyncAccountIds)
	})

	t.Run("trainer can cancel a pending assignment without an active contract", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentPendingSelection)
		svc := svcFor(repo, notif, trainerUser(trainer))

		_, err := svc.CancelAssignment(context.Background(), assignment.Id)
		require.NoError(t, err)
		require.NotNil(t, repo.cancelledAssignment)
	})

	t.Run("owning client can cancel", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		svc := svcFor(repo, notif, clientUser(client))

		_, err := svc.CancelAssignment(context.Background(), assignment.Id)
		require.NoError(t, err)
		require.NotNil(t, repo.cancelledAssignment)
	})

	t.Run("unrelated user is forbidden", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		svc := svcFor(repo, notif, trainerUser(other))

		_, err := svc.CancelAssignment(context.Background(), assignment.Id)
		require.Error(t, err)
		assert.Nil(t, repo.cancelledAssignment)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("already cancelled assignment is a conflict", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentCancelled)
		svc := svcFor(repo, notif, trainerUser(trainer))

		_, err := svc.CancelAssignment(context.Background(), assignment.Id)
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrProgramAssignmentNotCancellable, appErr.Code)
		assert.Nil(t, repo.cancelledAssignment)
	})

	t.Run("current user error propagates", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		svc := NewProgramService(repo, nil, nil, notif, noopActivityRecorder{}, &noopDashboardCache{}, &currentUserStub{getErr: errors.New("no user")}, &testLogger{})
		_, err := svc.CancelAssignment(context.Background(), assignment.Id)
		require.Error(t, err)
	})

	t.Run("get assignment error propagates", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		repo.getAssignmentErr = errors.New("not found")
		_, err := svcFor(repo, notif, trainerUser(trainer)).CancelAssignment(context.Background(), assignment.Id)
		require.Error(t, err)
	})

	t.Run("repo cancel error propagates without syncing", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		repo.cancelErr = errors.New("db down")
		_, err := svcFor(repo, notif, trainerUser(trainer)).CancelAssignment(context.Background(), assignment.Id)
		require.Error(t, err)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("training max lookup error propagates", func(t *testing.T) {
		repo, assignment, notif := setup(entities.ProgramAssignmentActive)
		repo.getTrainingMaxesErr = errors.New("db down")
		_, err := svcFor(repo, notif, trainerUser(trainer)).CancelAssignment(context.Background(), assignment.Id)
		require.Error(t, err)
	})
}

func TestWorkoutService_Delete_ReopensScheduledSession(t *testing.T) {
	userId, workoutId := uuid.New(), uuid.New()

	run := func(reopened int) *notifServiceStub {
		workoutRepo := &workoutRepoStub{workout: createTestWorkout(workoutId, userId, "Workout"), reopenedSessions: reopened}
		notif := &notifServiceStub{}
		current := &workoutCurrentUserStub{user: clientUser(userId)}
		svc := NewWorkoutService(workoutRepo, &workoutExerciseTemplateRepoStub{}, &workoutContractRepoStub{}, &workoutRoutineRepoStub{}, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		require.NoError(t, svc.Delete(context.Background(), workoutId))
		return notif
	}

	t.Run("calendar is re-synced when a completed session was reopened", func(t *testing.T) {
		notif := run(1)
		assert.Equal(t, []string{SyncPrograms}, notif.syncTargets, "last sync must tell devices to refresh the calendar")
	})

	t.Run("only workouts are synced when no session was linked", func(t *testing.T) {
		notif := run(0)
		assert.Equal(t, []string{SyncWorkouts}, notif.syncTargets)
	})
}
