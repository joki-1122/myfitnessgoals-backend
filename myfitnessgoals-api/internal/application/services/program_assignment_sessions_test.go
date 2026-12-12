package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProgramService_ListAssignmentSessions(t *testing.T) {
	client, trainer, other := uuid.New(), uuid.New(), uuid.New()
	assignment := func() *entities.ProgramAssignment {
		return &entities.ProgramAssignment{Id: uuid.New(), ClientId: client, TrainerId: trainer, Status: entities.ProgramAssignmentActive}
	}
	sessions := func(a *entities.ProgramAssignment) []entities.ScheduledSession {
		day := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)
		return []entities.ScheduledSession{
			{Id: uuid.New(), AssignmentId: a.Id, ClientId: client, TrainerId: trainer, RoutineId: uuid.New(), ScheduledDate: day, Status: entities.ScheduledSessionDone},
			{Id: uuid.New(), AssignmentId: a.Id, ClientId: client, TrainerId: trainer, RoutineId: uuid.New(), ScheduledDate: day.AddDate(0, 0, 2), Status: entities.ScheduledSessionPlanned},
		}
	}

	t.Run("the assignment's trainer gets the calendar, no contract needed", func(t *testing.T) {
		a := assignment()
		repo := &programRepoStub{assignmentResult: a, assignmentSessions: sessions(a)}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		got, err := svc.ListAssignmentSessions(context.Background(), a.Id)
		require.NoError(t, err)
		require.Len(t, got, 2)
		assert.Equal(t, time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC), got[0].ScheduledDate)
		assert.Equal(t, string(entities.ScheduledSessionDone), got[0].Status)
	})

	t.Run("the owning client gets their own calendar", func(t *testing.T) {
		a := assignment()
		repo := &programRepoStub{assignmentResult: a, assignmentSessions: sessions(a)}
		svc := newProgramSvc(repo, &currentUserStub{user: clientUser(client)})

		got, err := svc.ListAssignmentSessions(context.Background(), a.Id)
		require.NoError(t, err)
		assert.Len(t, got, 2)
	})

	t.Run("an empty calendar is an empty list, not null", func(t *testing.T) {
		repo := &programRepoStub{assignmentResult: assignment()}
		svc := newProgramSvc(repo, &currentUserStub{user: clientUser(client)})

		got, err := svc.ListAssignmentSessions(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Empty(t, got)
	})

	t.Run("anyone else is forbidden", func(t *testing.T) {
		repo := &programRepoStub{assignmentResult: assignment()}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(other)})

		_, err := svc.ListAssignmentSessions(context.Background(), uuid.New())
		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedProgramAccess, appErr.Code)
	})

	t.Run("errors propagate", func(t *testing.T) {
		svc := newProgramSvc(&programRepoStub{getAssignmentErr: errors.New("not found")}, &currentUserStub{user: trainerUser(trainer)})
		_, err := svc.ListAssignmentSessions(context.Background(), uuid.New())
		require.Error(t, err)

		repo := &programRepoStub{assignmentResult: assignment(), assignmentSessionsErr: errors.New("db down")}
		svc = newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})
		_, err = svc.ListAssignmentSessions(context.Background(), uuid.New())
		require.Error(t, err)

		svc = newProgramSvc(&programRepoStub{}, &currentUserStub{getErr: errors.New("no user")})
		_, err = svc.ListAssignmentSessions(context.Background(), uuid.New())
		require.Error(t, err)
	})
}

func TestProgramService_Update_LocksScheduledClientCopy(t *testing.T) {
	trainer, client := uuid.New(), uuid.New()
	r1, r2 := uuid.New(), uuid.New()
	weeks := []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Thursday, r2))}

	clientCopy := func() *entities.Program {
		p, err := entities.NewProgram("PPL", nil, &client, trainer, 4, weeks)
		require.NoError(t, err)
		return p
	}
	update := func(p *entities.Program, title string, duration int, w []commands.ProgramWeekCommand) *commands.UpdateProgramCommand {
		return &commands.UpdateProgramCommand{Id: p.Id, Title: title, DurationWeeks: duration, WeekTemplates: w}
	}

	t.Run("changing the days of a scheduled copy is rejected with a conflict", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy(), hasActiveAssignment: true}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		moved := []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Friday, r2))}
		_, err := svc.Update(context.Background(), update(repo.getResult, "PPL", 4, moved))

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrProgramStructureLocked, appErr.Code)
		assert.Nil(t, repo.updated, "nothing may be saved")
	})

	t.Run("changing the length of a scheduled copy is rejected", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy(), hasActiveAssignment: true}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Update(context.Background(), update(repo.getResult, "PPL", 6, weeks))
		require.Error(t, err)
		assert.Nil(t, repo.updated)
	})

	t.Run("renaming a scheduled copy is allowed without a lookup", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy(), hasActiveAssignment: true}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		dto, err := svc.Update(context.Background(), update(repo.getResult, "PPL for Ivan", 4, weeks))
		require.NoError(t, err)
		assert.Equal(t, "PPL for Ivan", dto.Title)
		assert.Zero(t, repo.hasActiveCalls)
	})

	t.Run("a copy that is not scheduled yet can be restructured", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy(), hasActiveAssignment: false}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Update(context.Background(), update(repo.getResult, "PPL", 6, weeks))
		require.NoError(t, err)
		require.NotNil(t, repo.updated)
		assert.Equal(t, 6, repo.updated.DurationWeeks)
	})

	t.Run("a trainer template is never locked", func(t *testing.T) {
		tpl, err := entities.NewProgram("PPL", nil, nil, trainer, 4, weeks)
		require.NoError(t, err)
		repo := &programRepoStub{getResult: tpl, hasActiveAssignment: true}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err = svc.Update(context.Background(), update(tpl, "PPL", 8, weeks))
		require.NoError(t, err)
		assert.Zero(t, repo.hasActiveCalls)
	})

	t.Run("lookup error propagates", func(t *testing.T) {
		repo := &programRepoStub{getResult: clientCopy(), hasActiveErr: errors.New("db down")}
		svc := newProgramSvc(repo, &currentUserStub{user: trainerUser(trainer)})

		_, err := svc.Update(context.Background(), update(repo.getResult, "PPL", 6, weeks))
		require.Error(t, err)
		assert.Nil(t, repo.updated)
	})
}
