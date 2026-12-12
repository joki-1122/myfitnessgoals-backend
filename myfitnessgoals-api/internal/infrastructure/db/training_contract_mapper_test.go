package db

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func TestTrainingContractMapper_OngoingMapsToNullEndDate(t *testing.T) {
	contract := &entities.TrainingContract{Id: uuid.New(), ContractStatus: valueobjects.Active}

	dbContract := toDbTrainingContract(contract)
	assert.Nil(t, dbContract.EndDate)

	back := toTrainingContract(dbContract)
	assert.True(t, back.IsOngoing())
}

func TestTrainingContractMapper_FixedEndDateRoundTrips(t *testing.T) {
	end := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	endDate := valueobjects.ContractEndDate(end)
	contract := &entities.TrainingContract{Id: uuid.New(), EndDate: &endDate}

	back := toTrainingContract(toDbTrainingContract(contract))

	require.NotNil(t, back.EndDate)
	assert.Equal(t, end, time.Time(*back.EndDate))
}

func TestTrainingContractMapper_ZeroEndDateIsOngoing(t *testing.T) {
	zero := time.Time{}

	back := toTrainingContract(&TrainingContract{Id: uuid.New(), EndDate: &zero})

	assert.True(t, back.IsOngoing())
}
