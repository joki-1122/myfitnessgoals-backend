package db

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

// TestDeleteRoutine_SoftDeletesRoutineExercisesAndSets guards #338. A hard
// DELETE violates fk_workouts_routine once a workout was performed from the
// routine, and it hides the removal from mobile sync. The routine and its
// children must be soft-deleted in a single transaction, and no DELETE may run.
func TestDeleteRoutine_SoftDeletesRoutineExercisesAndSets(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewRoutineRepository(db, &mockLogger{})
	routineID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "sets" SET "deleted_at"=`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), routineID).
		WillReturnResult(sqlmock.NewResult(0, 6))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "exercises" SET "deleted_at"=`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), routineID).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "routines" SET "deleted_at"=`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), routineID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repo.DeleteRoutine(context.Background(), routineID)

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteRoutine_RollsBackOnError(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewRoutineRepository(db, &mockLogger{})
	routineID := uuid.New()
	dbErr := errors.New("connection reset")

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "sets"`)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "exercises"`)).
		WillReturnError(dbErr)
	mock.ExpectRollback()

	err := repo.DeleteRoutine(context.Background(), routineID)

	require.ErrorIs(t, err, dbErr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetRoutine_ExcludesSoftDeleted ensures a deleted routine reads as a 404
// (not a 500), so it can no longer be fetched, edited, deleted again or assigned.
func TestGetRoutine_ExcludesSoftDeleted(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewRoutineRepository(db, &mockLogger{})
	routineID := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(`WHERE id = $1 AND deleted_at IS NULL`)).
		WithArgs(routineID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, err := repo.GetRoutine(context.Background(), routineID)

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrRoutineNotFound, appErr.Code)
	assert.Equal(t, http.StatusNotFound, appErr.HTTPStatus)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetRoutineCreatorId_IncludesSoftDeleted ensures the trainer can still be
// resolved for workouts whose source routine has been deleted.
func TestGetRoutineCreatorId_IncludesSoftDeleted(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewRoutineRepository(db, &mockLogger{})
	routineID := uuid.New()
	trainerID := uuid.New()

	mock.ExpectQuery(`SELECT "created_by" FROM "routines" WHERE id = \$1 LIMIT \$2$`).
		WithArgs(routineID, 1).
		WillReturnRows(sqlmock.NewRows([]string{"created_by"}).AddRow(trainerID))

	got, err := repo.GetRoutineCreatorId(context.Background(), routineID)

	require.NoError(t, err)
	assert.Equal(t, trainerID, got)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetRoutineCreatorId_NotFound(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewRoutineRepository(db, &mockLogger{})

	mock.ExpectQuery(regexp.QuoteMeta(`FROM "routines"`)).
		WillReturnRows(sqlmock.NewRows([]string{"created_by"}))

	_, err := repo.GetRoutineCreatorId(context.Background(), uuid.New())

	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}
