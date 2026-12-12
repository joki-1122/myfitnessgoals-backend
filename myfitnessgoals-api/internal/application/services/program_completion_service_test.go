package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// syncRecorder keeps every SilentSync call, not just the last one.
type syncRecorder struct {
	routineNotifStub
	calls []uuid.UUIDs
}

func (r *syncRecorder) SilentSync(_ context.Context, accountIds uuid.UUIDs, _ ...string) error {
	r.calls = append(r.calls, accountIds)
	return nil
}

func TestProgramCompletionService_CompleteFinishedPrograms(t *testing.T) {
	trainerA, trainerB := uuid.New(), uuid.New()
	clientA, clientB, clientC := uuid.New(), uuid.New(), uuid.New()
	fixedNow := time.Date(2026, 11, 19, 23, 10, 0, 0, time.UTC)

	newSvc := func(repo *programRepoStub, notif *syncRecorder, cache *spyDashboardCache) *ProgramCompletionService {
		svc := NewProgramCompletionService(repo, notif, cache, &testLogger{})
		svc.now = func() time.Time { return fixedNow }
		return svc
	}

	t.Run("syncs both sides of every completed block and invalidates each trainer once", func(t *testing.T) {
		repo := &programRepoStub{completedAssignments: []entities.ProgramAssignment{
			{Id: uuid.New(), ClientId: clientA, TrainerId: trainerA},
			{Id: uuid.New(), ClientId: clientB, TrainerId: trainerA},
			{Id: uuid.New(), ClientId: clientC, TrainerId: trainerB},
		}}
		notif, cache := &syncRecorder{}, &spyDashboardCache{}

		result, err := newSvc(repo, notif, cache).CompleteFinishedPrograms(context.Background())
		require.NoError(t, err)

		assert.Equal(t, 3, result.Completed)
		assert.Equal(t, fixedNow, repo.completeCalledAt, "the repo decides 'today' from the service clock")
		require.Len(t, notif.calls, 3)
		assert.ElementsMatch(t, uuid.UUIDs{clientA, trainerA}, notif.calls[0])
		assert.ElementsMatch(t, uuid.UUIDs{clientC, trainerB}, notif.calls[2])
		assert.ElementsMatch(t, []uuid.UUID{trainerA, trainerB}, cache.invalidated)
	})

	t.Run("nothing finished means no pushes", func(t *testing.T) {
		notif := &syncRecorder{}
		result, err := newSvc(&programRepoStub{}, notif, &spyDashboardCache{}).CompleteFinishedPrograms(context.Background())
		require.NoError(t, err)
		assert.Equal(t, 0, result.Completed)
		assert.Empty(t, notif.calls)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		repo := &programRepoStub{completeErr: errors.New("db down")}
		_, err := newSvc(repo, &syncRecorder{}, &spyDashboardCache{}).CompleteFinishedPrograms(context.Background())
		require.Error(t, err)
	})

	t.Run("admin trigger delegates to the job", func(t *testing.T) {
		repo := &programRepoStub{completedAssignments: []entities.ProgramAssignment{{Id: uuid.New(), ClientId: clientA, TrainerId: trainerA}}}
		admin := newAdminJobsServiceForTest(newAdminJobsTestDeps()).
			WithProgramCompletion(newSvc(repo, &syncRecorder{}, &spyDashboardCache{}))

		result, err := admin.RunProgramCompletion(context.Background(), "admin@example.com")
		require.NoError(t, err)
		assert.Equal(t, 1, result.Completed)
	})
}

// planQueueRecorder captures what the program service hands the debounced
// "your coach updated your plan" queue.
type planQueueRecorder struct {
	changes []PlanChange
}

func (q *planQueueRecorder) QueuePlanChange(_ context.Context, change *PlanChange) {
	q.changes = append(q.changes, *change)
}

func TestProgramService_PlanNotifications(t *testing.T) {
	client, trainer := uuid.New(), uuid.New()
	r1, r2 := uuid.New(), uuid.New()

	activeSetup := func() (*programRepoStub, *entities.ProgramAssignment) {
		program, _ := entities.NewProgram("PPL", nil, &client, trainer, 4, []commands.ProgramWeekCommand{
			weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Friday, r2)),
		})
		assignment, _ := entities.NewProgramAssignment(program.Id, client, trainer)
		require.NoError(t, assignment.Schedule(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), "Europe/Zagreb"))
		return &programRepoStub{assignmentResult: assignment, getResult: program}, assignment
	}
	svcFor := func(repo *programRepoStub, user uuid.UUID, isTrainer bool, queue *planQueueRecorder) *ProgramService {
		cur := &currentUserStub{user: clientUser(user)}
		if isTrainer {
			cur = &currentUserStub{user: trainerUser(user)}
		}
		return NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: true}, &routineNotifStub{}, noopActivityRecorder{}, &noopDashboardCache{}, cur, &testLogger{}).
			WithPlanNotifier(queue)
	}
	moveCmd := func(id uuid.UUID) *commands.MoveScheduledWeekdayCommand {
		return &commands.MoveScheduledWeekdayCommand{AssignmentId: id, FromWeekday: time.Friday, ToWeekday: time.Saturday}
	}

	t.Run("trainer moving a training day notifies the client about the program", func(t *testing.T) {
		repo, assignment := activeSetup()
		queue := &planQueueRecorder{}

		_, err := svcFor(repo, trainer, true, queue).MoveScheduledWeekday(context.Background(), moveCmd(assignment.Id))
		require.NoError(t, err)

		require.Len(t, queue.changes, 1)
		got := queue.changes[0]
		assert.Equal(t, client, got.ClientId)
		assert.Equal(t, repositories.PlanChangeUpdated, got.Variant)
		assert.Equal(t, repositories.PlanSubjectProgram, got.SubjectType)
		assert.Equal(t, assignment.ProgramId, got.SubjectId)
	})

	t.Run("client moving their own day sends no plan notification", func(t *testing.T) {
		repo, assignment := activeSetup()
		queue := &planQueueRecorder{}

		_, err := svcFor(repo, client, false, queue).MoveScheduledWeekday(context.Background(), moveCmd(assignment.Id))
		require.NoError(t, err)
		assert.Empty(t, queue.changes, "a client's own change is not news to them")
	})

	t.Run("trainer rescheduling a session queues the session's routine", func(t *testing.T) {
		repo, assignment := activeSetup()
		session := &entities.ScheduledSession{Id: uuid.New(), AssignmentId: assignment.Id, ClientId: client, TrainerId: trainer, RoutineId: r1, Status: entities.ScheduledSessionPlanned}
		repo.sessionResult = session
		queue := &planQueueRecorder{}

		_, err := svcFor(repo, trainer, true, queue).RescheduleSession(context.Background(), &commands.RescheduleSessionCommand{SessionId: session.Id, NewDate: time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC)})
		require.NoError(t, err)

		require.Len(t, queue.changes, 1)
		assert.Equal(t, repositories.PlanSubjectRoutine, queue.changes[0].SubjectType, "the flush resolves a program routine to its program")
		assert.Equal(t, r1, queue.changes[0].SubjectId)
	})

	t.Run("without a notifier the program service still works", func(t *testing.T) {
		repo, assignment := activeSetup()
		svc := NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: true}, &routineNotifStub{}, noopActivityRecorder{}, &noopDashboardCache{}, &currentUserStub{user: trainerUser(trainer)}, &testLogger{})

		_, err := svc.MoveScheduledWeekday(context.Background(), moveCmd(assignment.Id))
		require.NoError(t, err)
	})
}
