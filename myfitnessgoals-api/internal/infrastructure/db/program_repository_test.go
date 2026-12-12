package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

// notFoundRepo builds a program repo backed by a mock connection that returns
// zero rows for the next query, simulating a missing record.
func notFoundRepo(t *testing.T) *GormProgramRepository {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	mock.ExpectQuery(".*").WillReturnRows(sqlmock.NewRows([]string{"id"}))

	return NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
}

// A missing program must surface as a typed 404, not a raw gorm error — a raw
// error leaks through the service/controller layers unwrapped and becomes a
// generic 500 (EXT_INTERNAL_ERROR) instead of a proper not-found response.
func TestProgramRepository_Get_NotFound(t *testing.T) {
	repo := notFoundRepo(t)

	_, err := repo.Get(context.Background(), uuid.New())
	require.Error(t, err)

	appErr, ok := err.(*apperrors.AppError)
	require.True(t, ok, "expected *apperrors.AppError, got %T: %v", err, err)
	assert.Equal(t, apperrors.NotFoundError, appErr.Type)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrProgramNotFound, appErr.Code)
}

// Same invariant for a missing program assignment — this is the exact bug that
// caused POST /program-assignments/{id}/schedule to 500 instead of 404 when
// given a program id (a client's copy) rather than a real assignment id.
func TestProgramRepository_GetAssignment_NotFound(t *testing.T) {
	repo := notFoundRepo(t)

	_, err := repo.GetAssignment(context.Background(), uuid.New())
	require.Error(t, err)

	appErr, ok := err.(*apperrors.AppError)
	require.True(t, ok, "expected *apperrors.AppError, got %T: %v", err, err)
	assert.Equal(t, apperrors.NotFoundError, appErr.Type)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrProgramAssignmentNotFound, appErr.Code)
}

// A missing scheduled session must also surface as a typed 404 — same
// invariant as Get/GetAssignment, needed by Phase 3's reschedule/complete
// flows so a bad or already-consumed session id 404s instead of 500ing.
func TestProgramRepository_GetScheduledSession_NotFound(t *testing.T) {
	repo := notFoundRepo(t)

	_, err := repo.GetScheduledSession(context.Background(), uuid.New())
	require.Error(t, err)

	appErr, ok := err.(*apperrors.AppError)
	require.True(t, ok, "expected *apperrors.AppError, got %T: %v", err, err)
	assert.Equal(t, apperrors.NotFoundError, appErr.Type)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrScheduledSessionNotFound, appErr.Code)
}

// HasPlannedSessionOnDate must report a conflict only for another PLANNED
// session on the SAME date in the SAME assignment — this is what stops a
// reschedule from silently landing two sessions on one day.
func TestProgramRepository_HasPlannedSessionOnDate(t *testing.T) {
	build := func(t *testing.T, count int64) *GormProgramRepository {
		t.Helper()
		sqlDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { _ = sqlDB.Close() })

		gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
		require.NoError(t, err)
		mock.ExpectQuery(".*").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(count))

		return NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)
	}

	t.Run("reports a conflict when another planned session occupies the date", func(t *testing.T) {
		repo := build(t, 1)
		has, err := repo.HasPlannedSessionOnDate(context.Background(), uuid.New(), time.Now(), uuid.New())
		require.NoError(t, err)
		assert.True(t, has)
	})

	t.Run("reports no conflict when the date is free", func(t *testing.T) {
		repo := build(t, 0)
		has, err := repo.HasPlannedSessionOnDate(context.Background(), uuid.New(), time.Now(), uuid.New())
		require.NoError(t, err)
		assert.False(t, has)
	})
}

// GetPaginated's trainer listing must return only reusable master templates
// (user_id IS NULL), never the per-client copies created by AssignToClient —
// otherwise a template assigned to N clients would show up as N+1 rows
// instead of one, breaking the program template library (#344).
func TestProgramRepository_GetPaginated_TrainerListingExcludesClientCopies(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	trainerId := uuid.New()

	mock.ExpectQuery(`(?s)SELECT count\(\*\).*FROM "programs".*WHERE \(created_by = \$1 AND user_id IS NULL\).*deleted_at IS NULL`).
		WithArgs(trainerId).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(`(?s)SELECT .*FROM "programs".*WHERE \(created_by = \$1 AND user_id IS NULL\).*deleted_at IS NULL`).
		WithArgs(trainerId, 20).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)

	programs, total, err := repo.GetPaginated(context.Background(), trainerId, "trainer", 1, 20, "")
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, programs)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Clients must still see their own assigned copies (user_id = clientId), not
// a filtered "masters only" view — that filter is trainer-specific.
func TestProgramRepository_GetPaginated_ClientListingUnfiltered(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	clientId := uuid.New()

	mock.ExpectQuery(`(?s)SELECT count\(\*\).*FROM "programs".*WHERE user_id = \$1.*deleted_at IS NULL`).
		WithArgs(clientId).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(`(?s)SELECT .*FROM "programs".*WHERE user_id = \$1.*deleted_at IS NULL`).
		WithArgs(clientId, 20).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	repo := NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository)

	programs, total, err := repo.GetPaginated(context.Background(), clientId, "client", 1, 20, "")
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, programs)
	assert.NoError(t, mock.ExpectationsWereMet())
}
