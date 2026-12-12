package services

import (
	"context"
	"errors"
	"testing"

	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonalRecordService_GetAllCurrentBests_Success(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	load := 100000

	prRepo := &personalRecordRepoStub{
		currentBests: []entities.PersonalRecord{
			{Id: uuid.New(), UserId: userId, ExerciseTemplateId: templateId, RecordType: valueobjects.RecordHeaviestLoad, LoadInGrams: &load},
		},
	}
	current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}

	svc := NewPersonalRecordService(prRepo, current, &testLogger{})

	records, err := svc.GetAllCurrentBests(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, templateId, records[0].ExerciseTemplateId)
	assert.Equal(t, string(valueobjects.RecordHeaviestLoad), records[0].RecordType)
}

func TestPersonalRecordService_GetAllCurrentBests_PropagatesCurrentUserError(t *testing.T) {
	current := &workoutCurrentUserStub{getErr: errors.New("no current user")}
	svc := NewPersonalRecordService(&noopPersonalRecordRepo{}, current, &testLogger{})

	_, err := svc.GetAllCurrentBests(context.Background())
	assert.Error(t, err)
}
