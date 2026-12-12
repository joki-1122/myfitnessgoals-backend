package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func routineDayCmd(weekday time.Weekday, routineId uuid.UUID) commands.ProgramDayCommand {
	return commands.ProgramDayCommand{Weekday: int(weekday), SlotType: "routine", RoutineId: &routineId}
}

func weekCmd(days ...commands.ProgramDayCommand) commands.ProgramWeekCommand {
	return commands.ProgramWeekCommand{Days: days}
}

type programRepoStub struct {
	created    *entities.Program
	updated    *entities.Program
	deletedID  uuid.UUID
	getResult  *entities.Program
	getErr     error
	createErr  error
	updateErr  error
	deleteErr  error
	listResult []entities.Program
	listTotal  int64
	listErr    error

	assignedProgram    *entities.Program
	assignedRoutines   []*entities.Routine
	assignedAssignment *entities.ProgramAssignment
	assignErr          error

	assignmentResult    *entities.ProgramAssignment
	getAssignmentErr    error
	scheduledAssignment *entities.ProgramAssignment
	scheduledSessions   []*entities.ScheduledSession
	scheduleErr         error

	sessionResult    *entities.ScheduledSession
	getSessionErr    error
	updatedSession   *entities.ScheduledSession
	updateSessionErr error
	hasConflict      bool
	hasConflictErr   error

	moveWeekdayAssignment *entities.ProgramAssignment
	moveWeekdayFrom       time.Weekday
	moveWeekdayTo         time.Weekday
	moveWeekdayNotBefore  time.Time
	moveWeekdayShifted    int
	moveWeekdayErr        error

	remindSessions []entities.ScheduledSession
	remindErr      error
	remindedIds    []uuid.UUID
	markRemindErr  error

	upsertedTrainingMaxesAssignment uuid.UUID
	upsertedTrainingMaxes           []entities.TrainingMax
	upsertTrainingMaxesErr          error
	trainingMaxesResult             []entities.TrainingMax
	getTrainingMaxesErr             error
	trainingMaxesByAssignment       map[uuid.UUID][]entities.TrainingMax
	getTrainingMaxesForAssignErr    error

	listAssignmentsResult    []entities.ProgramAssignment
	listAssignmentsTotal     int64
	listAssignmentsErr       error
	listAssignmentsClientId  uuid.UUID
	listAssignmentsTrainerId *uuid.UUID

	cancelledAssignment *entities.ProgramAssignment
	cancelRemoved       int
	cancelErr           error

	completedAssignments []entities.ProgramAssignment
	completeErr          error
	completeCalledAt     time.Time

	programSummaries   map[uuid.UUID]repositories.ProgramSummary
	programSummaryErr  error
	programSummaryArgs []uuid.UUID

	assignmentSessions    []entities.ScheduledSession
	assignmentSessionsErr error
	hasActiveAssignment   bool
	hasActiveErr          error
	hasActiveCalls        int
	hasOpenAssignment     bool
	hasOpenErr            error
	hasOpenCalls          int
}

func (r *programRepoStub) ListAssignmentSessions(_ context.Context, _ uuid.UUID) ([]entities.ScheduledSession, error) {
	if r.assignmentSessionsErr != nil {
		return nil, r.assignmentSessionsErr
	}
	return r.assignmentSessions, nil
}

func (r *programRepoStub) HasActiveAssignmentForProgram(_ context.Context, _ uuid.UUID) (bool, error) {
	r.hasActiveCalls++
	return r.hasActiveAssignment, r.hasActiveErr
}

func (r *programRepoStub) HasOpenAssignmentForProgram(_ context.Context, _ uuid.UUID) (bool, error) {
	r.hasOpenCalls++
	return r.hasOpenAssignment, r.hasOpenErr
}

func (r *programRepoStub) GetProgramSummaries(_ context.Context, programIds []uuid.UUID) (map[uuid.UUID]repositories.ProgramSummary, error) {
	r.programSummaryArgs = programIds
	if r.programSummaryErr != nil {
		return nil, r.programSummaryErr
	}
	if r.programSummaries == nil {
		return map[uuid.UUID]repositories.ProgramSummary{}, nil
	}
	return r.programSummaries, nil
}

func (r *programRepoStub) ListClientAssignments(_ context.Context, clientId uuid.UUID, trainerId *uuid.UUID, _, _ int) ([]entities.ProgramAssignment, int64, error) {
	r.listAssignmentsClientId = clientId
	r.listAssignmentsTrainerId = trainerId
	if r.listAssignmentsErr != nil {
		return nil, 0, r.listAssignmentsErr
	}
	return r.listAssignmentsResult, r.listAssignmentsTotal, nil
}

func (r *programRepoStub) CompleteFinishedAssignments(_ context.Context, now time.Time) ([]entities.ProgramAssignment, error) {
	r.completeCalledAt = now
	if r.completeErr != nil {
		return nil, r.completeErr
	}
	return r.completedAssignments, nil
}

func (r *programRepoStub) CancelAssignment(_ context.Context, assignment *entities.ProgramAssignment) (int, error) {
	r.cancelledAssignment = assignment
	if r.cancelErr != nil {
		return 0, r.cancelErr
	}
	return r.cancelRemoved, nil
}

func (r *programRepoStub) Create(_ context.Context, program *entities.Program) error {
	r.created = program
	return r.createErr
}

func (r *programRepoStub) Get(_ context.Context, _ uuid.UUID) (*entities.Program, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.getResult, nil
}

func (r *programRepoStub) Update(_ context.Context, program *entities.Program) error {
	r.updated = program
	return r.updateErr
}

func (r *programRepoStub) Delete(_ context.Context, id uuid.UUID) error {
	r.deletedID = id
	return r.deleteErr
}

func (r *programRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _ string) ([]entities.Program, int64, error) {
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.listResult, r.listTotal, nil
}

func (r *programRepoStub) AssignCopy(_ context.Context, programCopy *entities.Program, routineCopies []*entities.Routine, assignment *entities.ProgramAssignment) error {
	r.assignedProgram = programCopy
	r.assignedRoutines = routineCopies
	r.assignedAssignment = assignment
	return r.assignErr
}

func (r *programRepoStub) SyncAssignments(_ context.Context, _ time.Time, _ *uuid.UUID, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.ProgramAssignment, error) {
	return nil, nil
}

func (r *programRepoStub) SyncScheduledSessions(_ context.Context, _ time.Time, _ *uuid.UUID, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.ScheduledSession, error) {
	return nil, nil
}

func (r *programRepoStub) GetAssignment(_ context.Context, _ uuid.UUID) (*entities.ProgramAssignment, error) {
	if r.getAssignmentErr != nil {
		return nil, r.getAssignmentErr
	}
	return r.assignmentResult, nil
}

func (r *programRepoStub) ScheduleBlock(_ context.Context, assignment *entities.ProgramAssignment, sessions []*entities.ScheduledSession) error {
	r.scheduledAssignment = assignment
	r.scheduledSessions = sessions
	return r.scheduleErr
}

func (r *programRepoStub) GetScheduledSession(_ context.Context, _ uuid.UUID) (*entities.ScheduledSession, error) {
	if r.getSessionErr != nil {
		return nil, r.getSessionErr
	}
	return r.sessionResult, nil
}

func (r *programRepoStub) UpdateScheduledSession(_ context.Context, session *entities.ScheduledSession) error {
	r.updatedSession = session
	return r.updateSessionErr
}

func (r *programRepoStub) HasPlannedSessionOnDate(_ context.Context, _ uuid.UUID, _ time.Time, _ uuid.UUID) (bool, error) {
	if r.hasConflictErr != nil {
		return false, r.hasConflictErr
	}
	return r.hasConflict, nil
}

func (r *programRepoStub) MoveScheduledWeekday(_ context.Context, assignment *entities.ProgramAssignment, fromWeekday, toWeekday time.Weekday, notBefore time.Time) (int, error) {
	r.moveWeekdayAssignment = assignment
	r.moveWeekdayFrom = fromWeekday
	r.moveWeekdayTo = toWeekday
	r.moveWeekdayNotBefore = notBefore
	if r.moveWeekdayErr != nil {
		return 0, r.moveWeekdayErr
	}
	return r.moveWeekdayShifted, nil
}

func (r *programRepoStub) UpsertTrainingMaxes(_ context.Context, assignmentId uuid.UUID, maxes []entities.TrainingMax) error {
	r.upsertedTrainingMaxesAssignment = assignmentId
	r.upsertedTrainingMaxes = maxes
	return r.upsertTrainingMaxesErr
}

func (r *programRepoStub) GetTrainingMaxes(_ context.Context, _ uuid.UUID) ([]entities.TrainingMax, error) {
	if r.getTrainingMaxesErr != nil {
		return nil, r.getTrainingMaxesErr
	}
	return r.trainingMaxesResult, nil
}

func (r *programRepoStub) GetTrainingMaxesForAssignments(_ context.Context, _ []uuid.UUID) (map[uuid.UUID][]entities.TrainingMax, error) {
	if r.getTrainingMaxesForAssignErr != nil {
		return nil, r.getTrainingMaxesForAssignErr
	}
	return r.trainingMaxesByAssignment, nil
}

func (r *programRepoStub) ListSessionsNeedingReminder(_ context.Context, _ time.Time) ([]entities.ScheduledSession, error) {
	if r.remindErr != nil {
		return nil, r.remindErr
	}
	return r.remindSessions, nil
}

func (r *programRepoStub) MarkSessionsReminded(_ context.Context, sessionIds []uuid.UUID, _ time.Time) error {
	r.remindedIds = sessionIds
	return r.markRemindErr
}

// newProgramSvc builds a ProgramService for tests that don't exercise assignment
// (routine/contract/notification/activity deps are unused there).
func newProgramSvc(repo *programRepoStub, cur *currentUserStub) *ProgramService {
	return NewProgramService(repo, nil, nil, &routineNotifStub{}, nil, &noopDashboardCache{}, cur, &testLogger{})
}

func TestProgramService_AssignToClient(t *testing.T) {
	trainer := uuid.New()
	client := uuid.New()
	r1 := uuid.New()

	newSource := func() *entities.Program {
		p, _ := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
		return p
	}
	loadG, reps, rpeV := 60000, 8, 8
	sourceRoutine, err := entities.NewRoutine("Push", nil, trainer, []commands.CreateExerciseCommand{{
		Index:              0,
		Title:              "Bench Press",
		ExerciseTemplateId: uuid.New(),
		Sets: []commands.CreateSetCommand{{
			Index:     0,
			Type:      "Normal",
			LoadGrams: &loadG,
			Reps:      &reps,
			RPE:       &rpeV,
		}},
	}})
	require.NoError(t, err)

	assignSvc := func(repo *programRepoStub, hasContract bool) *ProgramService {
		return NewProgramService(
			repo,
			&routineRepoStub{routine: sourceRoutine},
			&trainingContractRepoStub{hasContract: hasContract},
			&routineNotifStub{},
			noopActivityRecorder{},
			&noopDashboardCache{},
			&currentUserStub{trainer: &entities.Trainer{Id: trainer}},
			&testLogger{},
		)
	}

	t.Run("copies program + routines and creates pending assignment", func(t *testing.T) {
		repo := &programRepoStub{getResult: newSource()}
		svc := assignSvc(repo, true)

		dto, err := svc.AssignToClient(context.Background(), &commands.AssignProgramToClientCommand{
			ProgramId: repo.getResult.Id, ClientId: client,
		})
		require.NoError(t, err)
		require.NotNil(t, dto)

		// Program copy is client-owned and distinct from the master.
		require.NotNil(t, repo.assignedProgram)
		require.NotNil(t, repo.assignedProgram.UserId)
		assert.Equal(t, client, *repo.assignedProgram.UserId)
		assert.NotEqual(t, repo.getResult.Id, repo.assignedProgram.Id)

		// One routine copy, client-owned and tagged as a program member.
		require.Len(t, repo.assignedRoutines, 1)
		rc := repo.assignedRoutines[0]
		require.NotNil(t, rc.UserId)
		assert.Equal(t, client, *rc.UserId)
		require.NotNil(t, rc.ProgramId)
		assert.Equal(t, repo.assignedProgram.Id, *rc.ProgramId)

		// The routine's exercises/sets are deep-copied into the client copy.
		require.Len(t, rc.Exercises, 1)
		assert.Equal(t, "Bench Press", rc.Exercises[0].Title)
		require.Len(t, rc.Exercises[0].Sets, 1)
		require.NotNil(t, rc.Exercises[0].Sets[0].Reps)
		assert.Equal(t, reps, *rc.Exercises[0].Sets[0].Reps)

		// The copy's week template points at the routine copy, not the source.
		require.Len(t, repo.assignedProgram.WeekTemplates, 1)
		require.Len(t, repo.assignedProgram.WeekTemplates[0].Days, 1)
		require.NotNil(t, repo.assignedProgram.WeekTemplates[0].Days[0].RoutineId)
		assert.Equal(t, rc.Id, *repo.assignedProgram.WeekTemplates[0].Days[0].RoutineId)

		// Assignment is pending_selection for this client.
		require.NotNil(t, repo.assignedAssignment)
		assert.Equal(t, entities.ProgramAssignmentPendingSelection, repo.assignedAssignment.Status)
		assert.Equal(t, client, repo.assignedAssignment.ClientId)
		assert.Equal(t, repo.assignedProgram.Id, repo.assignedAssignment.ProgramId)
	})

	t.Run("no active contract is forbidden", func(t *testing.T) {
		repo := &programRepoStub{getResult: newSource()}
		svc := assignSvc(repo, false)

		_, err := svc.AssignToClient(context.Background(), &commands.AssignProgramToClientCommand{
			ProgramId: repo.getResult.Id, ClientId: client,
		})
		require.Error(t, err)
		assert.Nil(t, repo.assignedProgram, "nothing persisted without a contract")
	})

	t.Run("repo assign error propagates", func(t *testing.T) {
		repo := &programRepoStub{getResult: newSource(), assignErr: errors.New("db down")}
		svc := assignSvc(repo, true)

		_, err := svc.AssignToClient(context.Background(), &commands.AssignProgramToClientCommand{
			ProgramId: repo.getResult.Id, ClientId: client,
		})
		require.Error(t, err)
	})
}

func TestProgramService_Duplicate(t *testing.T) {
	trainer := uuid.New()
	other := uuid.New()
	client := uuid.New()
	r1 := uuid.New()

	newTemplate := func() *entities.Program {
		p, _ := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
		return p
	}

	t.Run("owner duplicates a template with a default title", func(t *testing.T) {
		source := newTemplate()
		repo := &programRepoStub{getResult: source}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		dto, err := svc.Duplicate(context.Background(), &commands.DuplicateProgramCommand{ProgramId: source.Id})
		require.NoError(t, err)
		require.NotNil(t, dto)
		assert.Equal(t, "PPL (Copy)", dto.Title)
		assert.NotEqual(t, source.Id, dto.ID)
		require.NotNil(t, repo.created)
		assert.NotEqual(t, source.Id, repo.created.Id)
		require.Len(t, repo.created.WeekTemplates, 1)
		assert.NotEqual(t, source.WeekTemplates[0].Id, repo.created.WeekTemplates[0].Id, "the copy's week templates must have independent ids")
	})

	t.Run("custom title overrides the default", func(t *testing.T) {
		source := newTemplate()
		repo := &programRepoStub{getResult: source}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		title := "My Custom Copy"
		dto, err := svc.Duplicate(context.Background(), &commands.DuplicateProgramCommand{ProgramId: source.Id, Title: &title})
		require.NoError(t, err)
		assert.Equal(t, title, dto.Title)
	})

	t.Run("non-owner forbidden", func(t *testing.T) {
		source := newTemplate()
		repo := &programRepoStub{getResult: source}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(other)})

		_, err := svc.Duplicate(context.Background(), &commands.DuplicateProgramCommand{ProgramId: source.Id})
		require.Error(t, err)
		assert.Nil(t, repo.created)
	})

	t.Run("cannot duplicate a client-assigned copy", func(t *testing.T) {
		assigned, _ := entities.NewProgram("PPL", nil, &client, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
		repo := &programRepoStub{getResult: assigned}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Duplicate(context.Background(), &commands.DuplicateProgramCommand{ProgramId: assigned.Id})
		require.Error(t, err)
		assert.Nil(t, repo.created)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		source := newTemplate()
		repo := &programRepoStub{getResult: source, createErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Duplicate(context.Background(), &commands.DuplicateProgramCommand{ProgramId: source.Id})
		require.Error(t, err)
	})
}

func TestProgramService_Schedule(t *testing.T) {
	client, trainer, other := uuid.New(), uuid.New(), uuid.New()
	r1 := uuid.New()

	// Copy program (2 weeks, 1 training day/week) + a pending assignment for the client.
	setup := func() (*programRepoStub, *entities.ProgramAssignment) {
		copyProgram, _ := entities.NewProgram("PPL", nil, &client, trainer, 2, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
		assignment, _ := entities.NewProgramAssignment(copyProgram.Id, client, trainer)
		return &programRepoStub{assignmentResult: assignment, getResult: copyProgram}, assignment
	}

	scheduleSvc := func(repo *programRepoStub, cur *currentUserStub, hasContract bool) *ProgramService {
		return NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: hasContract}, &routineNotifStub{}, noopActivityRecorder{}, &noopDashboardCache{}, cur, &testLogger{})
	}

	cmd := func(id uuid.UUID) *commands.ScheduleProgramCommand {
		return &commands.ScheduleProgramCommand{
			AssignmentId:   id,
			StartDate:      time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), // Monday
			ClientTimezone: "UTC",
		}
	}

	t.Run("owning client schedules and generates the block", func(t *testing.T) {
		repo, assignment := setup()
		svc := scheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		dto, err := svc.Schedule(context.Background(), cmd(assignment.Id))
		require.NoError(t, err)
		require.NotNil(t, dto)
		assert.Equal(t, string(entities.ProgramAssignmentActive), dto.Status)
		assert.Equal(t, 2, dto.SessionsGenerated) // 2 weeks x 1 training day
		require.Len(t, repo.scheduledSessions, 2)
		assert.Equal(t, client, repo.scheduledSessions[0].ClientId)
	})

	t.Run("assignment trainer with contract schedules", func(t *testing.T) {
		repo, assignment := setup()
		svc := scheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: trainer, Type: "trainer"}}, true)

		_, err := svc.Schedule(context.Background(), cmd(assignment.Id))
		require.NoError(t, err)
		assert.Len(t, repo.scheduledSessions, 2)
	})

	t.Run("unrelated user is forbidden", func(t *testing.T) {
		repo, assignment := setup()
		svc := scheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: other, Type: "trainer"}}, false)

		_, err := svc.Schedule(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
		assert.Nil(t, repo.scheduledSessions)
	})

	t.Run("invalid timezone is rejected", func(t *testing.T) {
		repo, assignment := setup()
		svc := scheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		bad := cmd(assignment.Id)
		bad.ClientTimezone = "Not/AZone"
		_, err := svc.Schedule(context.Background(), bad)
		require.Error(t, err)
	})

	t.Run("already scheduled is rejected", func(t *testing.T) {
		repo, assignment := setup()
		require.NoError(t, assignment.Schedule(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), "UTC"))
		svc := scheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		_, err := svc.Schedule(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
	})

	t.Run("invalidates the assignment trainer's dashboard cache", func(t *testing.T) {
		repo, assignment := setup()
		spy := &spyDashboardCache{}
		svc := NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: false}, &routineNotifStub{}, noopActivityRecorder{}, spy, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, &testLogger{})

		_, err := svc.Schedule(context.Background(), cmd(assignment.Id))
		require.NoError(t, err)
		require.Len(t, spy.invalidated, 1)
		assert.Equal(t, trainer, spy.invalidated[0])
	})
}

func trainerUser(id uuid.UUID) *shared.CurrentUser {
	return &shared.CurrentUser{Id: id, Type: "trainer"}
}

func TestProgramService_RescheduleSession(t *testing.T) {
	client, trainer, other := uuid.New(), uuid.New(), uuid.New()

	newSession := func() *entities.ScheduledSession {
		return &entities.ScheduledSession{
			Id:            uuid.New(),
			AssignmentId:  uuid.New(),
			ClientId:      client,
			TrainerId:     trainer,
			RoutineId:     uuid.New(),
			ScheduledDate: time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC),
			Status:        entities.ScheduledSessionPlanned,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		}
	}

	setup := func(session *entities.ScheduledSession) *programRepoStub {
		assignment := &entities.ProgramAssignment{
			Id:             session.AssignmentId,
			ClientId:       client,
			TrainerId:      trainer,
			ClientTimezone: "UTC",
		}
		return &programRepoStub{sessionResult: session, assignmentResult: assignment}
	}

	rescheduleSvc := func(repo *programRepoStub, cur *currentUserStub, hasContract bool) *ProgramService {
		return NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: hasContract}, &routineNotifStub{}, noopActivityRecorder{}, &noopDashboardCache{}, cur, &testLogger{})
	}

	cmd := func(sessionId uuid.UUID, newDate time.Time) *commands.RescheduleSessionCommand {
		return &commands.RescheduleSessionCommand{SessionId: sessionId, NewDate: newDate}
	}

	t.Run("owning client reschedules a planned session", func(t *testing.T) {
		session := newSession()
		repo := setup(session)
		svc := rescheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		newDate := time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)
		dto, err := svc.RescheduleSession(context.Background(), cmd(session.Id, newDate))

		require.NoError(t, err)
		require.NotNil(t, dto)
		assert.Equal(t, newDate, dto.ScheduledDate)
		require.NotNil(t, repo.updatedSession)
		assert.Equal(t, newDate, repo.updatedSession.ScheduledDate)
		require.NotNil(t, repo.updatedSession.OriginalDate)
		assert.Equal(t, time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC), *repo.updatedSession.OriginalDate)
	})

	t.Run("assignment trainer with contract reschedules", func(t *testing.T) {
		session := newSession()
		repo := setup(session)
		svc := rescheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: trainer, Type: "trainer"}}, true)

		_, err := svc.RescheduleSession(context.Background(), cmd(session.Id, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)))
		require.NoError(t, err)
		require.NotNil(t, repo.updatedSession)
	})

	t.Run("unrelated user is forbidden", func(t *testing.T) {
		session := newSession()
		repo := setup(session)
		svc := rescheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: other, Type: "trainer"}}, false)

		_, err := svc.RescheduleSession(context.Background(), cmd(session.Id, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)))
		require.Error(t, err)
		assert.Nil(t, repo.updatedSession)
	})

	t.Run("rejects a date collision with another planned session", func(t *testing.T) {
		session := newSession()
		repo := setup(session)
		repo.hasConflict = true
		svc := rescheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		_, err := svc.RescheduleSession(context.Background(), cmd(session.Id, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)))
		require.Error(t, err)
		assert.Nil(t, repo.updatedSession)
	})

	t.Run("rejects rescheduling an already-done session", func(t *testing.T) {
		session := newSession()
		session.Status = entities.ScheduledSessionDone
		repo := setup(session)
		svc := rescheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		_, err := svc.RescheduleSession(context.Background(), cmd(session.Id, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)))
		require.Error(t, err)
		assert.Nil(t, repo.updatedSession)
	})

	t.Run("invalid assignment timezone is rejected", func(t *testing.T) {
		session := newSession()
		repo := setup(session)
		repo.assignmentResult.ClientTimezone = "Not/AZone"
		svc := rescheduleSvc(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		_, err := svc.RescheduleSession(context.Background(), cmd(session.Id, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)))
		require.Error(t, err)
		assert.Nil(t, repo.updatedSession)
	})

	t.Run("invalidates the session's trainer dashboard cache", func(t *testing.T) {
		session := newSession()
		repo := setup(session)
		spy := &spyDashboardCache{}
		svc := NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: false}, &routineNotifStub{}, noopActivityRecorder{}, spy, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, &testLogger{})

		_, err := svc.RescheduleSession(context.Background(), cmd(session.Id, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)))
		require.NoError(t, err)
		require.Len(t, spy.invalidated, 1)
		assert.Equal(t, trainer, spy.invalidated[0])
	})
}

func TestProgramService_MoveScheduledWeekday(t *testing.T) {
	client, trainer, other := uuid.New(), uuid.New(), uuid.New()
	r1, r2, r3 := uuid.New(), uuid.New(), uuid.New()

	// Trainer sets Mon/Thu/Fri; the assignment is already active.
	setup := func() (*programRepoStub, *entities.ProgramAssignment) {
		program, _ := entities.NewProgram("PPL", nil, &client, trainer, 4, []commands.ProgramWeekCommand{
			weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Thursday, r2), routineDayCmd(time.Friday, r3)),
		})
		assignment, _ := entities.NewProgramAssignment(program.Id, client, trainer)
		require.NoError(t, assignment.Schedule(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), "Europe/Zagreb"))
		return &programRepoStub{assignmentResult: assignment, getResult: program}, assignment
	}

	svcFor := func(repo *programRepoStub, cur *currentUserStub, hasContract bool) *ProgramService {
		return NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: hasContract}, &routineNotifStub{}, noopActivityRecorder{}, &noopDashboardCache{}, cur, &testLogger{})
	}

	cmd := func(id uuid.UUID) *commands.MoveScheduledWeekdayCommand {
		return &commands.MoveScheduledWeekdayCommand{AssignmentId: id, FromWeekday: time.Friday, ToWeekday: time.Saturday}
	}

	t.Run("owning client moves a training day and the override is persisted", func(t *testing.T) {
		repo, assignment := setup()
		repo.moveWeekdayShifted = 4
		svc := svcFor(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		dto, err := svc.MoveScheduledWeekday(context.Background(), cmd(assignment.Id))
		require.NoError(t, err)
		require.NotNil(t, dto)
		assert.Equal(t, 4, dto.SessionsGenerated, "carries the shifted-session count")
		require.Len(t, dto.WeekdayOverrides, 1)
		assert.Equal(t, int(time.Friday), dto.WeekdayOverrides[0].FromWeekday)
		assert.Equal(t, int(time.Saturday), dto.WeekdayOverrides[0].ToWeekday)

		require.NotNil(t, repo.moveWeekdayAssignment)
		assert.Equal(t, time.Friday, repo.moveWeekdayFrom)
		assert.Equal(t, time.Saturday, repo.moveWeekdayTo)
	})

	t.Run("assignment trainer with contract moves a day", func(t *testing.T) {
		repo, assignment := setup()
		svc := svcFor(repo, &currentUserStub{user: &shared.CurrentUser{Id: trainer, Type: "trainer"}}, true)

		_, err := svc.MoveScheduledWeekday(context.Background(), cmd(assignment.Id))
		require.NoError(t, err)
	})

	t.Run("unrelated user is forbidden", func(t *testing.T) {
		repo, assignment := setup()
		svc := svcFor(repo, &currentUserStub{user: &shared.CurrentUser{Id: other, Type: "trainer"}}, false)

		_, err := svc.MoveScheduledWeekday(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
		assert.Nil(t, repo.moveWeekdayAssignment)
	})

	t.Run("moving onto an already-training day is rejected", func(t *testing.T) {
		repo, assignment := setup()
		svc := svcFor(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		bad := cmd(assignment.Id)
		bad.ToWeekday = time.Monday
		_, err := svc.MoveScheduledWeekday(context.Background(), bad)
		require.Error(t, err)
		assert.Nil(t, repo.moveWeekdayAssignment, "nothing persisted when the entity rejects the move")
	})

	t.Run("repo error propagates", func(t *testing.T) {
		repo, assignment := setup()
		repo.moveWeekdayErr = errors.New("db down")
		svc := svcFor(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}}, false)

		_, err := svc.MoveScheduledWeekday(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
	})
}

func TestProgramService_SetTrainingMaxes(t *testing.T) {
	client, trainer, other := uuid.New(), uuid.New(), uuid.New()
	routineId, exerciseId := uuid.New(), uuid.New()

	setup := func() (*programRepoStub, *entities.ProgramAssignment) {
		assignment := &entities.ProgramAssignment{Id: uuid.New(), ClientId: client, TrainerId: trainer}
		return &programRepoStub{assignmentResult: assignment}, assignment
	}

	svcFor := func(repo *programRepoStub, cur *currentUserStub) *ProgramService {
		return NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: true}, &routineNotifStub{}, nil, &noopDashboardCache{}, cur, &testLogger{})
	}

	cmd := func(id uuid.UUID) *commands.SetTrainingMaxesCommand {
		return &commands.SetTrainingMaxesCommand{
			AssignmentId: id,
			TrainingMaxes: []commands.TrainingMaxCommand{
				{RoutineId: routineId, ExerciseTemplateId: exerciseId, LoadInGrams: 60000},
			},
		}
	}

	t.Run("assignment trainer sets training maxes", func(t *testing.T) {
		repo, assignment := setup()
		repo.trainingMaxesResult = []entities.TrainingMax{
			{RoutineId: routineId, ExerciseTemplateId: exerciseId, LoadInGrams: 60000},
		}
		svc := svcFor(repo, &currentUserStub{user: trainerUser(trainer)})

		dto, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.NoError(t, err)
		require.NotNil(t, dto)
		require.Len(t, dto.TrainingMaxes, 1)
		assert.Equal(t, 60000, dto.TrainingMaxes[0].LoadInGrams)

		assert.Equal(t, assignment.Id, repo.upsertedTrainingMaxesAssignment)
		require.Len(t, repo.upsertedTrainingMaxes, 1)
		assert.Equal(t, routineId, repo.upsertedTrainingMaxes[0].RoutineId)
	})

	t.Run("owning client is forbidden", func(t *testing.T) {
		repo, assignment := setup()
		svc := svcFor(repo, &currentUserStub{user: &shared.CurrentUser{Id: client, Type: "client"}})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err, "training maxes are trainer-authored; the client must not be able to set them")
		assert.Nil(t, repo.upsertedTrainingMaxes)
	})

	t.Run("unrelated trainer is forbidden", func(t *testing.T) {
		repo, assignment := setup()
		svc := svcFor(repo, &currentUserStub{user: trainerUser(other)})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
		assert.Nil(t, repo.upsertedTrainingMaxes)
	})

	t.Run("get assignment error propagates", func(t *testing.T) {
		repo, assignment := setup()
		repo.getAssignmentErr = errors.New("not found")
		svc := svcFor(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
	})

	t.Run("former trainer without an active contract is forbidden", func(t *testing.T) {
		repo, assignment := setup()
		svc := NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: false}, &routineNotifStub{}, nil, &noopDashboardCache{}, &currentUserStub{user: trainerUser(trainer)}, &testLogger{})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
		assert.Nil(t, repo.upsertedTrainingMaxes, "an ended contract must block prescription changes")
	})

	t.Run("contract lookup error propagates", func(t *testing.T) {
		repo, assignment := setup()
		svc := NewProgramService(repo, nil, &trainingContractRepoStub{err: errors.New("db down")}, &routineNotifStub{}, nil, &noopDashboardCache{}, &currentUserStub{user: trainerUser(trainer)}, &testLogger{})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
		assert.Nil(t, repo.upsertedTrainingMaxes)
	})

	t.Run("repo upsert error propagates", func(t *testing.T) {
		repo, assignment := setup()
		repo.upsertTrainingMaxesErr = errors.New("db down")
		svc := svcFor(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
	})

	t.Run("repo get-after-upsert error propagates", func(t *testing.T) {
		repo, assignment := setup()
		repo.getTrainingMaxesErr = errors.New("db down")
		svc := svcFor(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.SetTrainingMaxes(context.Background(), cmd(assignment.Id))
		require.Error(t, err)
	})
}

func TestProgramService_Create(t *testing.T) {
	trainer := uuid.New()
	r1 := uuid.New()

	t.Run("success", func(t *testing.T) {
		repo := &programRepoStub{}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		dto, err := svc.Create(context.Background(), &commands.CreateProgramCommand{
			Title: "PPL", DurationWeeks: 4, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
		})

		require.NoError(t, err)
		require.NotNil(t, dto)
		assert.Equal(t, "PPL", dto.Title)
		assert.Equal(t, trainer, dto.CreatedBy)
		require.NotNil(t, repo.created)
		assert.Equal(t, trainer, repo.created.CreatedBy)
	})

	t.Run("current user error", func(t *testing.T) {
		repo := &programRepoStub{}
		svc := newProgramSvc(repo, &currentUserStub{getErr: errors.New("no user")})

		_, err := svc.Create(context.Background(), &commands.CreateProgramCommand{Title: "PPL", DurationWeeks: 4, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))}})
		require.Error(t, err)
		assert.Nil(t, repo.created)
	})

	t.Run("invalid command rejected by entity", func(t *testing.T) {
		repo := &programRepoStub{}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Create(context.Background(), &commands.CreateProgramCommand{Title: "PPL", DurationWeeks: 4, WeekTemplates: nil})
		require.Error(t, err)
		assert.Nil(t, repo.created, "repo must not be called on invalid entity")
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &programRepoStub{createErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Create(context.Background(), &commands.CreateProgramCommand{Title: "PPL", DurationWeeks: 4, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))}})
		require.Error(t, err)
	})
}

func TestProgramService_Get(t *testing.T) {
	trainer := uuid.New()
	other := uuid.New()
	program, err := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, uuid.New()))})
	require.NoError(t, err)

	t.Run("owner can read", func(t *testing.T) {
		repo := &programRepoStub{getResult: program}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		dto, err := svc.Get(context.Background(), program.Id)
		require.NoError(t, err)
		assert.Equal(t, program.Id, dto.ID)
	})

	t.Run("non-owner forbidden", func(t *testing.T) {
		repo := &programRepoStub{getResult: program}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(other)})

		_, err := svc.Get(context.Background(), program.Id)
		require.Error(t, err)
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &programRepoStub{getErr: errors.New("not found")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Get(context.Background(), program.Id)
		require.Error(t, err)
	})
}

func TestProgramService_Update(t *testing.T) {
	trainer := uuid.New()
	other := uuid.New()
	r1, r2 := uuid.New(), uuid.New()

	newProgram := func() *entities.Program {
		p, _ := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
		return p
	}

	t.Run("owner updates", func(t *testing.T) {
		repo := &programRepoStub{getResult: newProgram()}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		dto, err := svc.Update(context.Background(), &commands.UpdateProgramCommand{
			Id: repo.getResult.Id, Title: "New", DurationWeeks: 8,
			WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Thursday, r2))},
		})
		require.NoError(t, err)
		assert.Equal(t, "New", dto.Title)
		assert.Equal(t, 8, dto.DurationWeeks)
		require.NotNil(t, repo.updated)
		require.Len(t, repo.updated.WeekTemplates, 1)
		assert.Len(t, repo.updated.WeekTemplates[0].Days, 2)
	})

	t.Run("non-owner forbidden", func(t *testing.T) {
		repo := &programRepoStub{getResult: newProgram()}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(other)})

		_, err := svc.Update(context.Background(), &commands.UpdateProgramCommand{
			Id: repo.getResult.Id, Title: "New", DurationWeeks: 8, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
		})
		require.Error(t, err)
		assert.Nil(t, repo.updated)
	})

	t.Run("invalid update rejected", func(t *testing.T) {
		repo := &programRepoStub{getResult: newProgram()}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Update(context.Background(), &commands.UpdateProgramCommand{
			Id: repo.getResult.Id, Title: "", DurationWeeks: 8, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
		})
		require.Error(t, err)
		assert.Nil(t, repo.updated)
	})

	t.Run("repo save error", func(t *testing.T) {
		repo := &programRepoStub{getResult: newProgram(), updateErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Update(context.Background(), &commands.UpdateProgramCommand{
			Id: repo.getResult.Id, Title: "New", DurationWeeks: 8, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
		})
		require.Error(t, err)
	})

	t.Run("get error", func(t *testing.T) {
		repo := &programRepoStub{getErr: errors.New("not found")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Update(context.Background(), &commands.UpdateProgramCommand{
			Id: uuid.New(), Title: "New", DurationWeeks: 8, WeekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
		})
		require.Error(t, err)
	})
}

func TestProgramService_Delete(t *testing.T) {
	trainer := uuid.New()
	other := uuid.New()
	program, err := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, uuid.New()))})
	require.NoError(t, err)

	t.Run("owner deletes", func(t *testing.T) {
		repo := &programRepoStub{getResult: program}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		require.NoError(t, svc.Delete(context.Background(), program.Id))
		assert.Equal(t, program.Id, repo.deletedID)
	})

	t.Run("non-owner forbidden", func(t *testing.T) {
		repo := &programRepoStub{getResult: program}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(other)})

		require.Error(t, svc.Delete(context.Background(), program.Id))
		assert.Equal(t, uuid.Nil, repo.deletedID)
	})

	t.Run("repo delete error", func(t *testing.T) {
		repo := &programRepoStub{getResult: program, deleteErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		require.Error(t, svc.Delete(context.Background(), program.Id))
	})

	t.Run("get error", func(t *testing.T) {
		repo := &programRepoStub{getErr: errors.New("not found")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		require.Error(t, svc.Delete(context.Background(), uuid.New()))
	})

	t.Run("a template is deleted without an assignment lookup", func(t *testing.T) {
		repo := &programRepoStub{getResult: program, hasOpenAssignment: true}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		require.NoError(t, svc.Delete(context.Background(), program.Id))
		assert.Zero(t, repo.hasOpenCalls)
	})

	client := uuid.New()
	clientCopy, err := entities.NewProgram("PPL", nil, &client, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, uuid.New()))})
	require.NoError(t, err)

	t.Run("a client copy with an open assignment is rejected with a conflict", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy, hasOpenAssignment: true}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		err := svc.Delete(context.Background(), clientCopy.Id)
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrProgramStructureLocked, appErr.Code)
		assert.Equal(t, uuid.Nil, repo.deletedID, "nothing may be deleted")
	})

	t.Run("a client copy with no open assignment is deleted", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		require.NoError(t, svc.Delete(context.Background(), clientCopy.Id))
		assert.Equal(t, clientCopy.Id, repo.deletedID)
		assert.Equal(t, 1, repo.hasOpenCalls)
	})

	t.Run("assignment lookup error is returned", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy, hasOpenErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		require.Error(t, svc.Delete(context.Background(), clientCopy.Id))
		assert.Equal(t, uuid.Nil, repo.deletedID)
	})
}

func TestProgramService_GetPaginated(t *testing.T) {
	trainer := uuid.New()
	program, err := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, uuid.New()))})
	require.NoError(t, err)

	repo := &programRepoStub{listResult: []entities.Program{*program}, listTotal: 1}
	svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

	resp, err := svc.GetPaginated(context.Background(), 1, 20, "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), resp.TotalItems)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, program.Id, resp.Items[0].ID)

	t.Run("current user error", func(t *testing.T) {
		repo := &programRepoStub{}
		svc := newProgramSvc(repo, &currentUserStub{getErr: errors.New("no user")})
		_, err := svc.GetPaginated(context.Background(), 1, 20, "")
		require.Error(t, err)
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &programRepoStub{listErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})
		_, err := svc.GetPaginated(context.Background(), 1, 20, "")
		require.Error(t, err)
	})
}
