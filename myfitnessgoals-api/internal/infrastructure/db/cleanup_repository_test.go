package db

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/entities"
)

func TestAnonymizeAccount_CascadesSoftDeleteToTrainingContracts(t *testing.T) {
	t.Run("client deletion cascades to contracts by client_id", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := &GormCleanupRepository{db: db, logger: &mockLogger{}}
		accountID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "accounts"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "clients"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "training_contracts" SET .* WHERE client_id = \$\d+ AND deleted_at IS NULL`).
			WithArgs(sqlmock.AnyArg(), accountID).
			WillReturnResult(sqlmock.NewResult(0, 2))
		mock.ExpectCommit()

		err := repo.AnonymizeAccount(context.Background(), accountID, entities.ClientAccount)
		require.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("trainer deletion cascades to contracts by trainer_id", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := &GormCleanupRepository{db: db, logger: &mockLogger{}}
		accountID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "accounts"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "trainers"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "training_contracts" SET .* WHERE trainer_id = \$\d+ AND deleted_at IS NULL`).
			WithArgs(sqlmock.AnyArg(), accountID).
			WillReturnResult(sqlmock.NewResult(0, 3))
		mock.ExpectCommit()

		err := repo.AnonymizeAccount(context.Background(), accountID, entities.TrainerAccount)
		require.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("wraps error when contract cascade UPDATE fails", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := &GormCleanupRepository{db: db, logger: &mockLogger{}}
		accountID := uuid.New()
		cascadeErr := errors.New("connection reset")

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "accounts"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "clients"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "training_contracts"`).
			WillReturnError(cascadeErr)
		mock.ExpectRollback()

		err := repo.AnonymizeAccount(context.Background(), accountID, entities.ClientAccount)
		require.Error(t, err)
		assert.ErrorIs(t, err, cascadeErr)
		assert.Contains(t, err.Error(), "cascade soft-delete training contracts")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("unknown account type skips contract cascade", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := &GormCleanupRepository{db: db, logger: &mockLogger{}}
		accountID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE "accounts"`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		// Neither "clients"/"trainers" nor "training_contracts" should be touched.

		err := repo.AnonymizeAccount(context.Background(), accountID, "admin")
		require.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
