package dtos

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/entities"
)

// TestToTrainingContractDto_LastActiveExposedToTrainersOnly is the privacy regression
// guard for last_active_at. A client's last activity must be visible ONLY to a trainer
// viewing their assigned clients — never to the client themselves and never on the
// mobile sync payload (the empty-userType path). If a refactor moves the assignment
// into the shared ToClientDto or the "" branch, the sync/client sub-tests fail.
func TestToTrainingContractDto_LastActiveExposedToTrainersOnly(t *testing.T) {
	lastActive := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	client := entities.Client{
		Id:      uuid.New(),
		Account: &entities.Account{LastActiveAt: lastActive},
	}
	contract := entities.TrainingContract{
		Id:        uuid.New(),
		ClientId:  client.Id,
		TrainerId: uuid.New(),
		Client:    client,
		Trainer:   entities.Trainer{Id: uuid.New()},
	}

	t.Run("trainer sees the client's last_active_at", func(t *testing.T) {
		dto := ToTrainingContractDto(&contract, "trainer")
		require.NotNil(t, dto.Client)
		require.NotNil(t, dto.Client.LastActiveAt)
		assert.Equal(t, lastActive, *dto.Client.LastActiveAt)
	})

	t.Run("client context does not carry the client object at all", func(t *testing.T) {
		dto := ToTrainingContractDto(&contract, "client")
		assert.Nil(t, dto.Client, "client context serializes the trainer, not the client")
	})

	t.Run("mobile sync (empty userType) populates client but omits last_active_at", func(t *testing.T) {
		dto := ToTrainingContractDto(&contract, "")
		require.NotNil(t, dto.Client)
		assert.Nil(t, dto.Client.LastActiveAt, "last_active_at must not leak into the mobile sync payload")
	})
}
