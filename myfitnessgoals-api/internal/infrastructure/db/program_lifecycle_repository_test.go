package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
)

func TestProgramRepository_CancelAssignment(t *testing.T) {
	cancelled := func() *entities.ProgramAssignment {
		return &entities.ProgramAssignment{Id: uuid.New(), Status: entities.ProgramAssignmentCancelled, UpdatedAt: time.Now().UTC()}
	}

	t.Run("cancels and soft-deletes still-planned sessions", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "program_assignments" SET .*status.* WHERE id = \$\d+ AND status IN \(\$\d+,\$\d+\)`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE "scheduled_sessions" SET .*deleted_at.* WHERE assignment_id = \$\d+ AND status = \$\d+ AND deleted_at IS NULL`).
			WillReturnResult(sqlmock.NewResult(0, 3))
		mock.ExpectCommit()

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		removed, err := repo.CancelAssignment(context.Background(), cancelled())

		require.NoError(t, err)
		assert.Equal(t, 3, removed)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rejects an assignment that is no longer pending or active", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "program_assignments"`).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectRollback()

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		_, err := repo.CancelAssignment(context.Background(), cancelled())

		require.Error(t, err)
		appErr, ok := err.(*apperrors.AppError)
		require.True(t, ok, "expected *apperrors.AppError, got %T", err)
		assert.Equal(t, apperrors.ErrProgramAssignmentNotCancellable, appErr.Code)
		assert.NoError(t, mock.ExpectationsWereMet(), "sessions must not be touched when the cancel guard fails")
	})
}

func TestProgramRepository_ListClientAssignments_FiltersByTrainer(t *testing.T) {
	gdb, mock := newMockGorm(t)
	clientId, trainerId := uuid.New(), uuid.New()

	mock.ExpectQuery(`(?s)SELECT count\(\*\) FROM "program_assignments" WHERE \(client_id = \$1 AND deleted_at IS NULL\) AND trainer_id = \$2`).
		WithArgs(clientId, trainerId).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`(?s)SELECT \* FROM "program_assignments" WHERE \(client_id = \$1 AND deleted_at IS NULL\) AND trainer_id = \$2 ORDER BY created_at DESC, id DESC LIMIT \$3 OFFSET \$4`).
		WithArgs(clientId, trainerId, 10, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_id", "trainer_id", "status"}).
			AddRow(uuid.New(), clientId, trainerId, "active"))

	repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
	items, total, err := repo.ListClientAssignments(context.Background(), clientId, &trainerId, 2, 10)

	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	assert.Equal(t, entities.ProgramAssignmentActive, items[0].Status)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Training maxes ride along in the assignment sync payload, which pages on
// program_assignments.updated_at — so changing them must bump that column or
// mobile never re-fetches the new values.
func TestProgramRepository_UpsertTrainingMaxes_BumpsAssignmentUpdatedAt(t *testing.T) {
	gdb, mock := newMockGorm(t)
	assignmentId := uuid.New()

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "program_assignment_training_maxes" .* ON CONFLICT`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "program_assignments" SET "updated_at"=\$1 WHERE id = \$2`).
		WithArgs(sqlmock.AnyArg(), assignmentId).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
	err := repo.UpsertTrainingMaxes(context.Background(), assignmentId, []entities.TrainingMax{
		{RoutineId: uuid.New(), ExerciseTemplateId: uuid.New(), LoadInGrams: 100000},
	})

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Moving Friday to Monday on a Thursday must not drag this week's Friday
// session back onto the Monday that has already passed.
func TestProgramRepository_MoveScheduledWeekday_SkipsMovesIntoThePast(t *testing.T) {
	gdb, mock := newMockGorm(t)
	assignmentId := uuid.New()
	thisFriday := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC) // Friday
	nextFriday := thisFriday.AddDate(0, 0, 7)
	thursday := time.Date(2026, 11, 19, 0, 0, 0, 0, time.FixedZone("CET", 3600))

	thisId, nextId := uuid.New(), uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT \* FROM "scheduled_sessions"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "assignment_id", "scheduled_date", "status"}).
			AddRow(thisId, assignmentId, thisFriday, "planned").
			AddRow(nextId, assignmentId, nextFriday, "planned"))
	// Only next week's session is checked for a conflict and moved.
	mock.ExpectQuery(`SELECT count\(\*\) FROM "scheduled_sessions"`).
		WithArgs(assignmentId, nextFriday.AddDate(0, 0, -4), "planned", nextId).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`UPDATE "program_assignments"`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "scheduled_sessions" SET .* WHERE id = \$\d+`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), nextId).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
	assignment := &entities.ProgramAssignment{Id: assignmentId, UpdatedAt: time.Now().UTC()}
	shifted, err := repo.MoveScheduledWeekday(context.Background(), assignment, time.Friday, time.Monday, thursday)

	require.NoError(t, err)
	assert.Equal(t, 1, shifted)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestWorkoutRepository_DeleteWorkout_ReopensCompletedSession(t *testing.T) {
	gdb, mock := newMockGorm(t)
	workoutId := uuid.New()

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "workouts" WHERE id = \$1`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "scheduled_sessions" SET .*completed_workout_id.* WHERE completed_workout_id = \$\d+ AND deleted_at IS NULL`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	repo := NewWorkoutRepository(gdb, &mockLogger{})
	reopened, err := repo.DeleteWorkout(context.Background(), workoutId)

	require.NoError(t, err)
	assert.Equal(t, 1, reopened)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCivilDate_IgnoresLocation(t *testing.T) {
	// 00:30 on the 20th in UTC+1 is still the 20th as a calendar date, even
	// though the same instant is the 19th in UTC.
	local := time.Date(2026, 11, 20, 0, 30, 0, 0, time.FixedZone("CET", 3600))
	assert.Equal(t, time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), civilDate(local))
}

// The block ends only when nothing is left dated today or later in the
// client's own timezone, so a missed session alone doesn't keep it open.
func TestProgramRepository_CompleteFinishedAssignments(t *testing.T) {
	gdb, mock := newMockGorm(t)
	now := time.Date(2026, 11, 19, 23, 10, 0, 0, time.UTC)
	id, clientId, trainerId := uuid.New(), uuid.New(), uuid.New()

	mock.ExpectQuery(`(?s)UPDATE program_assignments pa\s+SET status = \$1, updated_at = \$2\s+WHERE pa.status = \$3.*NOT EXISTS.*ss.scheduled_date >= \(\$4::timestamptz AT TIME ZONE COALESCE\(pa.client_timezone, 'UTC'\)\)::date.*RETURNING pa.id, pa.client_id, pa.trainer_id`).
		WithArgs("completed", now, "active", now).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_id", "trainer_id"}).AddRow(id, clientId, trainerId))

	repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
	completed, err := repo.CompleteFinishedAssignments(context.Background(), now)

	require.NoError(t, err)
	require.Len(t, completed, 1)
	assert.Equal(t, id, completed[0].Id)
	assert.Equal(t, clientId, completed[0].ClientId)
	assert.Equal(t, trainerId, completed[0].TrainerId)
	assert.Equal(t, entities.ProgramAssignmentCompleted, completed[0].Status)
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestProgramRepository_GetProgramSummaries(t *testing.T) {
	t.Run("one query for the whole page, deleted programs included", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		a, b := uuid.New(), uuid.New()

		mock.ExpectQuery(`SELECT id, title, duration_weeks FROM programs WHERE id IN \(\$1,\$2\)$`).
			WithArgs(a, b).
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "duration_weeks"}).
				AddRow(a, "Strength block", 8).
				AddRow(b, "Old program", 4))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		got, err := repo.GetProgramSummaries(context.Background(), []uuid.UUID{a, b})

		require.NoError(t, err)
		assert.Equal(t, "Strength block", got[a].Title)
		assert.Equal(t, 8, got[a].DurationWeeks)
		assert.Equal(t, 4, got[b].DurationWeeks)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("an empty page runs no query", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)

		got, err := repo.GetProgramSummaries(context.Background(), nil)

		require.NoError(t, err)
		assert.Empty(t, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
