package db

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A withdrawn (or rejected/cancelled/completed) request must not block a new
// contract for the same pair (#353): only pending, active and scheduled (an
// accepted renewal, #392) contracts are live.
func TestExistsByClientAndTrainer_OnlyLiveContractsCount(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormTrainingContractRepository(db, &mockLogger{})
	clientID, trainerID := uuid.New(), uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "training_contracts" WHERE (client_id = $1 AND trainer_id = $2) AND contract_status IN ($3, $4, $5) AND deleted_at IS NULL`)).
		WithArgs(clientID, trainerID, "pending", "active", "scheduled").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	exists, err := repo.ExistsByClientAndTrainer(context.Background(), clientID, trainerID)

	require.NoError(t, err)
	assert.False(t, exists)
	assert.NoError(t, mock.ExpectationsWereMet())
}
