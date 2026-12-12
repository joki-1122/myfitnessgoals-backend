package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func dayFromToday(days int) string {
	return time.Now().AddDate(0, 0, days).Format(utils.DateOnlyLayout)
}

func requireAppError(t *testing.T, err error, errType apperrors.ErrorType) {
	t.Helper()
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, errType, appErr.Type)
}

func TestNewTrainingContract_WithoutEndDateIsOngoing(t *testing.T) {
	contract, err := NewTrainingContract(dayFromToday(0), "", uuid.New(), uuid.New(), InitiatedByTrainer)

	require.NoError(t, err)
	assert.True(t, contract.IsOngoing())
	assert.Nil(t, contract.EndDate)
}

func TestNewTrainingContract_WithoutStartDateStartsToday(t *testing.T) {
	contract, err := NewTrainingContract("", "", uuid.New(), uuid.New(), InitiatedByClient)

	require.NoError(t, err)
	assert.Equal(t, dayFromToday(0), time.Time(contract.StartDate).Format(utils.DateOnlyLayout))
}

func TestNewTrainingContract_WithEndDateIsFixed(t *testing.T) {
	contract, err := NewTrainingContract(dayFromToday(0), dayFromToday(30), uuid.New(), uuid.New(), InitiatedByTrainer)

	require.NoError(t, err)
	assert.False(t, contract.IsOngoing())
	assert.Equal(t, dayFromToday(30), time.Time(*contract.EndDate).Format(utils.DateOnlyLayout))
}

func TestNewTrainingContract_EndBeforeStartIsRejected(t *testing.T) {
	_, err := NewTrainingContract(dayFromToday(10), dayFromToday(5), uuid.New(), uuid.New(), InitiatedByTrainer)

	requireAppError(t, err, apperrors.ValidationError)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrStartDateAfterEnd, appErr.Code)
}

func activeOngoingContract() *TrainingContract {
	return &TrainingContract{
		Id:             uuid.New(),
		ClientId:       uuid.New(),
		TrainerId:      uuid.New(),
		StartDate:      valueobjects.ContractStartDate(time.Now().AddDate(0, -1, 0)),
		ContractStatus: valueobjects.Active,
		InitiatedBy:    InitiatedByTrainer,
	}
}

func TestTrainingContract_ChangeEndDate_TrainerSetsAndRemovesEnd(t *testing.T) {
	contract := activeOngoingContract()
	before := contract.UpdatedAt

	require.NoError(t, contract.ChangeEndDate(contract.TrainerId, TrainerAccount, dayFromToday(14)))
	assert.False(t, contract.IsOngoing())
	assert.Equal(t, dayFromToday(14), time.Time(*contract.EndDate).Format(utils.DateOnlyLayout))
	assert.True(t, contract.UpdatedAt.After(before))

	require.NoError(t, contract.ChangeEndDate(contract.TrainerId, TrainerAccount, ""))
	assert.True(t, contract.IsOngoing())
}

func TestTrainingContract_ChangeEndDate_OnlyOwnTrainer(t *testing.T) {
	contract := activeOngoingContract()

	requireAppError(t, contract.ChangeEndDate(contract.ClientId, ClientAccount, dayFromToday(14)), apperrors.ForbiddenError)
	requireAppError(t, contract.ChangeEndDate(uuid.New(), TrainerAccount, dayFromToday(14)), apperrors.ForbiddenError)
	assert.True(t, contract.IsOngoing(), "refused changes leave the contract as it was")
}

func TestTrainingContract_ChangeEndDate_RequiresActive(t *testing.T) {
	for _, status := range []valueobjects.ContractStatus{valueobjects.Pending, valueobjects.Cancelled, valueobjects.Completed} {
		contract := activeOngoingContract()
		contract.ContractStatus = status

		requireAppError(t, contract.ChangeEndDate(contract.TrainerId, TrainerAccount, ""), apperrors.ValidationError)
	}
}

func TestTrainingContract_ChangeEndDate_RejectsPastAndInvalidDates(t *testing.T) {
	contract := activeOngoingContract()

	requireAppError(t, contract.ChangeEndDate(contract.TrainerId, TrainerAccount, dayFromToday(-1)), apperrors.ValidationError)
	requireAppError(t, contract.ChangeEndDate(contract.TrainerId, TrainerAccount, "2026-12-01"), apperrors.ValidationError)
	assert.True(t, contract.IsOngoing())
}

func TestTrainingContract_NewRenewal_RefusedForOngoing(t *testing.T) {
	contract := activeOngoingContract()

	_, err := contract.NewRenewal(contract.TrainerId, TrainerAccount, dayFromToday(60))

	requireAppError(t, err, apperrors.ValidationError)
}
