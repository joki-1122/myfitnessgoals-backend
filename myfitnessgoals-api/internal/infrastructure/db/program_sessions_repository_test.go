package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProgramRepository_ListAssignmentSessions(t *testing.T) {
	t.Run("one assignment's live sessions, oldest first", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		assignmentId := uuid.New()
		day := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)

		mock.ExpectQuery(`SELECT \* FROM "scheduled_sessions" WHERE assignment_id = \$1 AND deleted_at IS NULL ORDER BY scheduled_date ASC, id ASC`).
			WithArgs(assignmentId).
			WillReturnRows(sqlmock.NewRows([]string{"id", "assignment_id", "client_id", "trainer_id", "routine_id", "scheduled_date", "status"}).
				AddRow(uuid.New(), assignmentId, uuid.New(), uuid.New(), uuid.New(), day, "done").
				AddRow(uuid.New(), assignmentId, uuid.New(), uuid.New(), uuid.New(), day.AddDate(0, 0, 2), "planned"))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		got, err := repo.ListAssignmentSessions(context.Background(), assignmentId)

		require.NoError(t, err)
		require.Len(t, got, 2)
		assert.Equal(t, assignmentId, got[0].AssignmentId)
		assert.Equal(t, "done", string(got[0].Status))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error is returned", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		mock.ExpectQuery(`SELECT \* FROM "scheduled_sessions"`).WillReturnError(errors.New("db down"))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		_, err := repo.ListAssignmentSessions(context.Background(), uuid.New())

		require.Error(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestProgramRepository_HasOpenAssignmentForProgram(t *testing.T) {
	t.Run("counts running and not-yet-started assignments", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		programId := uuid.New()

		mock.ExpectQuery(`SELECT count\(\*\) FROM "program_assignments" WHERE program_id = \$1 AND status IN \(\$2,\$3\) AND deleted_at IS NULL`).
			WithArgs(programId, "active", "pending_selection", 1).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		got, err := repo.HasOpenAssignmentForProgram(context.Background(), programId)

		require.NoError(t, err)
		assert.True(t, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error is returned", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		mock.ExpectQuery(`SELECT count\(\*\) FROM "program_assignments"`).WillReturnError(errors.New("db down"))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		_, err := repo.HasOpenAssignmentForProgram(context.Background(), uuid.New())

		require.Error(t, err)
	})
}

func TestProgramRepository_HasActiveAssignmentForProgram(t *testing.T) {
	t.Run("true when an active assignment uses the program", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		programId := uuid.New()

		mock.ExpectQuery(`SELECT count\(\*\) FROM "program_assignments" WHERE program_id = \$1 AND status = \$2 AND deleted_at IS NULL`).
			WithArgs(programId, "active", 1).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		got, err := repo.HasActiveAssignmentForProgram(context.Background(), programId)

		require.NoError(t, err)
		assert.True(t, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("false when none is active", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		mock.ExpectQuery(`SELECT count\(\*\) FROM "program_assignments"`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		got, err := repo.HasActiveAssignmentForProgram(context.Background(), uuid.New())

		require.NoError(t, err)
		assert.False(t, got)
	})

	t.Run("query error is returned", func(t *testing.T) {
		gdb, mock := newMockGorm(t)
		mock.ExpectQuery(`SELECT count\(\*\) FROM "program_assignments"`).WillReturnError(errors.New("db down"))

		repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
		_, err := repo.HasActiveAssignmentForProgram(context.Background(), uuid.New())

		require.Error(t, err)
	})
}
