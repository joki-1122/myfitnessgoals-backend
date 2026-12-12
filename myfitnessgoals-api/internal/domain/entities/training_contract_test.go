package entities

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func newPendingContract(initiatedBy string) *TrainingContract {
	return &TrainingContract{
		Id:             uuid.New(),
		ClientId:       uuid.New(),
		TrainerId:      uuid.New(),
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    initiatedBy,
	}
}

// Only the sender of a pending request may withdraw it (#353).
func TestTrainingContract_Withdraw_Authorization(t *testing.T) {
	tests := []struct {
		name        string
		initiatedBy string
		actor       func(c *TrainingContract) (uuid.UUID, string)
		wantErr     bool
	}{
		{
			name:        "client withdraws own client-initiated request",
			initiatedBy: InitiatedByClient,
			actor:       func(c *TrainingContract) (uuid.UUID, string) { return c.ClientId, ClientAccount },
		},
		{
			name:        "trainer withdraws own trainer-initiated request",
			initiatedBy: InitiatedByTrainer,
			actor:       func(c *TrainingContract) (uuid.UUID, string) { return c.TrainerId, TrainerAccount },
		},
		{
			name:        "recipient trainer cannot withdraw client-initiated request",
			initiatedBy: InitiatedByClient,
			actor:       func(c *TrainingContract) (uuid.UUID, string) { return c.TrainerId, TrainerAccount },
			wantErr:     true,
		},
		{
			name:        "recipient client cannot withdraw trainer-initiated request",
			initiatedBy: InitiatedByTrainer,
			actor:       func(c *TrainingContract) (uuid.UUID, string) { return c.ClientId, ClientAccount },
			wantErr:     true,
		},
		{
			name:        "unrelated client cannot withdraw",
			initiatedBy: InitiatedByClient,
			actor:       func(_ *TrainingContract) (uuid.UUID, string) { return uuid.New(), ClientAccount },
			wantErr:     true,
		},
		{
			name:        "sender id with wrong account type cannot withdraw",
			initiatedBy: InitiatedByClient,
			actor:       func(c *TrainingContract) (uuid.UUID, string) { return c.ClientId, TrainerAccount },
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contract := newPendingContract(tt.initiatedBy)
			userID, userType := tt.actor(contract)

			err := contract.Withdraw(userID, userType)

			if tt.wantErr {
				var appErr *apperrors.AppError
				require.True(t, errors.As(err, &appErr))
				assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
				assert.Equal(t, valueobjects.Pending, contract.ContractStatus, "status must not change")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, valueobjects.Withdrawn, contract.ContractStatus)
			assert.False(t, contract.UpdatedAt.IsZero())
		})
	}
}

// Answered or finished requests cannot be withdrawn, even by the sender (#353).
func TestTrainingContract_Withdraw_RequiresPending(t *testing.T) {
	for _, status := range []valueobjects.ContractStatus{
		valueobjects.Active,
		valueobjects.Rejected,
		valueobjects.Cancelled,
		valueobjects.Completed,
		valueobjects.Withdrawn,
	} {
		t.Run(string(status), func(t *testing.T) {
			contract := newPendingContract(InitiatedByClient)
			contract.ContractStatus = status

			err := contract.Withdraw(contract.ClientId, ClientAccount)

			var appErr *apperrors.AppError
			require.True(t, errors.As(err, &appErr))
			assert.Equal(t, apperrors.ErrInvalidContractState, appErr.Code)
			assert.Equal(t, status, contract.ContractStatus)
		})
	}
}

func TestTrainingContract_RecipientId(t *testing.T) {
	clientInitiated := newPendingContract(InitiatedByClient)
	assert.Equal(t, clientInitiated.TrainerId, clientInitiated.RecipientId())

	trainerInitiated := newPendingContract(InitiatedByTrainer)
	assert.Equal(t, trainerInitiated.ClientId, trainerInitiated.RecipientId())
}

// Withdrawn must stay distinguishable from a recipient's rejection.
func TestContractStatus_WithdrawnIsDistinctAndValid(t *testing.T) {
	status, err := valueobjects.NewContractStatus("withdrawn")
	require.NoError(t, err)
	assert.Equal(t, valueobjects.Withdrawn, status)
	assert.NotEqual(t, valueobjects.Rejected, status)
}
