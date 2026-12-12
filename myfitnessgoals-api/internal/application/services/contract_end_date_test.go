package services

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

func changeEndDate(t *testing.T, svc *TrainingContractService, contractId uuid.UUID, endDate string) (*dtos.TrainingContractDto, error) {
	t.Helper()
	return svc.ChangeEndDate(context.Background(), &commands.ChangeTrainingContractEndDateCommand{
		TrainingContractId: contractId,
		EndDate:            endDate,
	})
}

func TestTrainingContractService_ChangeEndDate_ExtendsFixedContract(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)
	newEnd := dateIn(60).Format(utils.DateOnlyLayout)

	dto, err := changeEndDate(t, svc, current.Id, newEnd)

	require.NoError(t, err)
	assert.Equal(t, newEnd, dto.EndDate)
	assert.False(t, dto.IsOngoing)
	require.Len(t, repo.updated, 1)
	assert.Empty(t, repo.created, "no renewal request is created")

	require.Len(t, notif.silent, 1)
	assert.ElementsMatch(t, uuid.UUIDs{trainerId, clientId}, notif.silent[0].accountIds)
	require.Len(t, notif.pushes, 1)
	push := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{clientId}, push.AccountIds)
	assert.Equal(t, localization.KeyTrainingContractEndDateChangedTitle, push.TitleKey)
	assert.Equal(t, localization.KeyTrainingContractEndDateChangedBody, push.BodyKey)
	assert.Equal(t, []interface{}{"Marta Kos", newEnd}, push.BodyArgs)
	assert.Equal(t, current.Id, *push.Id)
}

func TestTrainingContractService_ChangeEndDate_MakesContractOngoing(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)

	dto, err := changeEndDate(t, svc, current.Id, "")

	require.NoError(t, err)
	assert.True(t, dto.IsOngoing)
	assert.Equal(t, "", dto.EndDate)
	assert.True(t, current.IsOngoing())
	require.Len(t, notif.pushes, 1)
	assert.Equal(t, localization.KeyTrainingContractNowOngoingBody, notif.pushes[0].BodyKey)
	assert.Equal(t, []interface{}{"Marta Kos"}, notif.pushes[0].BodyArgs)
}

func TestTrainingContractService_ChangeEndDate_ClientIsForbidden(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}, notif)

	_, err := changeEndDate(t, svc, current.Id, "")

	assertAppErrorType(t, err, apperrors.ForbiddenError)
	assert.Empty(t, repo.updated)
	assert.Empty(t, notif.pushes)
}

func TestTrainingContractService_ChangeEndDate_RefusedWhileRenewalPending(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	repo.pendingRenew = true
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)

	_, err := changeEndDate(t, svc, current.Id, "")

	assertAppErrorType(t, err, apperrors.ConflictError)
	assert.Empty(t, repo.updated)
	assert.Empty(t, notif.silent)
}

func TestTrainingContractService_ChangeEndDate_RequiresActiveContract(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	current.ContractStatus = valueobjects.Cancelled
	repo := newRenewalContractRepo(current)
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	_, err := changeEndDate(t, svc, current.Id, "")

	assertAppErrorType(t, err, apperrors.ValidationError)
	assert.Empty(t, repo.updated)
}

func TestTrainingContractService_ChangeEndDate_PropagatesLookupErrors(t *testing.T) {
	trainerId := uuid.New()
	user := &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}

	missing := renewalService(newRenewalContractRepo(), user, &pushRecorder{})
	_, err := changeEndDate(t, missing, uuid.New(), "")
	assertAppErrorType(t, err, apperrors.NotFoundError)

	current := activeContractEnding(trainerId, uuid.New(), dateIn(5))
	repo := newRenewalContractRepo(current)
	repo.pendingErr = stderrors.New("db down")
	_, err = changeEndDate(t, renewalService(repo, user, &pushRecorder{}), current.Id, "")
	require.Error(t, err)
	assert.Empty(t, repo.updated)
}

func TestTrainingContractService_ChangeEndDate_PushFailureStillSucceeds(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	notif := &pushRecorder{pushErr: stderrors.New("fcm down")}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)

	_, err := changeEndDate(t, svc, current.Id, dateIn(30).Format(utils.DateOnlyLayout))

	require.NoError(t, err)
	require.Len(t, repo.updated, 1)
}

func TestTrainingContractDto_OngoingContract(t *testing.T) {
	contract := &entities.TrainingContract{
		Id:             uuid.New(),
		StartDate:      valueobjects.ContractStartDate(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)),
		ContractStatus: valueobjects.Active,
	}

	dto := dtos.ToTrainingContractDto(contract, "")

	assert.True(t, dto.IsOngoing)
	assert.Equal(t, "", dto.EndDate, "released mobile builds expect a string, never null")
	assert.Equal(t, "01-11-2026", dto.StartDate)
}

func TestTrainingContractService_New_OngoingWithoutDates(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	repo := newRenewalContractRepo()
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	err := svc.New(context.Background(), &commands.NewTrainingContractCommand{ClientId: clientId})

	require.NoError(t, err)
	require.Len(t, repo.created, 1)
	assert.True(t, repo.created[0].IsOngoing())
	assert.Equal(t, time.Now().Format(utils.DateOnlyLayout), time.Time(repo.created[0].StartDate).Format(utils.DateOnlyLayout))
}
