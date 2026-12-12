package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

// renewalContractRepo is an in-memory contract repository for renewal flows.
type renewalContractRepo struct {
	*stubContractRepository
	byId         map[uuid.UUID]*entities.TrainingContract
	created      []*entities.TrainingContract
	updatedAll   []*entities.TrainingContract
	updated      []*entities.TrainingContract
	pendingRenew bool
	pendingAfter bool // GetOpenRenewal finds a pending renewal after a failed Create (race)
	paginated    []entities.TrainingContract
	createErr    error
	activeCount  int
	getErr       error
	pendingErr   error
	updateAllErr error
}

func newRenewalContractRepo(contracts ...*entities.TrainingContract) *renewalContractRepo {
	repo := &renewalContractRepo{stubContractRepository: &stubContractRepository{}, byId: map[uuid.UUID]*entities.TrainingContract{}}
	for _, c := range contracts {
		repo.byId[c.Id] = c
	}
	return repo
}

func (r *renewalContractRepo) GetById(_ context.Context, id uuid.UUID) (*entities.TrainingContract, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if c, ok := r.byId[id]; ok {
		return c, nil
	}
	return nil, apperrors.NewNotFoundError(apperrors.ErrContractNotFound, "training_contract_not_found")
}

func (r *renewalContractRepo) Create(_ context.Context, c *entities.TrainingContract) error {
	if r.createErr != nil {
		r.pendingRenew = r.pendingAfter
		return r.createErr
	}
	r.created = append(r.created, c)
	r.byId[c.Id] = c
	return nil
}

func (r *renewalContractRepo) Update(_ context.Context, c *entities.TrainingContract) error {
	r.updated = append(r.updated, c)
	return nil
}

func (r *renewalContractRepo) UpdateAll(_ context.Context, contracts ...*entities.TrainingContract) error {
	r.updatedAll = append(r.updatedAll, contracts...)
	return r.updateAllErr
}

// GetOpenRenewal finds a pending or scheduled renewal among the stored
// contracts; pendingRenew fakes one that isn't stored.
func (r *renewalContractRepo) GetOpenRenewal(_ context.Context, id uuid.UUID) (*entities.TrainingContract, error) {
	if r.pendingErr != nil {
		return nil, r.pendingErr
	}
	if r.pendingRenew {
		return &entities.TrainingContract{Id: uuid.New(), RenewedFromId: &id, ContractStatus: valueobjects.Pending}, nil
	}
	for _, c := range r.byId {
		if c.RenewedFromId != nil && *c.RenewedFromId == id &&
			(c.ContractStatus == valueobjects.Pending || c.ContractStatus == valueobjects.Scheduled) {
			return c, nil
		}
	}
	return nil, nil
}

func (r *renewalContractRepo) GetOpenRenewals(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	out := map[uuid.UUID]entities.TrainingContract{}
	for _, id := range ids {
		open, err := r.GetOpenRenewal(ctx, id)
		if err != nil {
			return nil, err
		}
		if open != nil {
			out[id] = *open
		}
	}
	return out, nil
}

func (r *renewalContractRepo) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _, _ string) ([]entities.TrainingContract, int64, error) {
	return r.paginated, int64(len(r.paginated)), nil
}

func (r *renewalContractRepo) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return r.activeCount, nil
}

func activeContractEnding(trainerId, clientId uuid.UUID, end time.Time) *entities.TrainingContract {
	endDate := valueobjects.ContractEndDate(end)
	return &entities.TrainingContract{
		Id:             uuid.New(),
		TrainerId:      trainerId,
		ClientId:       clientId,
		StartDate:      valueobjects.ContractStartDate(end.AddDate(0, -3, 0)),
		EndDate:        &endDate,
		ContractStatus: valueobjects.Active,
		InitiatedBy:    entities.InitiatedByClient,
		Trainer:        entities.Trainer{Id: trainerId, FirstName: "Marta", LastName: "Kos"},
		Client:         entities.Client{Id: clientId, FirstName: "Ana", LastName: "Horvat"},
	}
}

func renewalService(repo *renewalContractRepo, user *shared.CurrentUser, notif *pushRecorder) *TrainingContractService {
	return &TrainingContractService{
		dashboardCache:      &noopDashboardCache{},
		contractRepo:        repo,
		trainerRepo:         &stubContractTrainerRepository{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: user},
		notificationService: notif,
		subscriptionService: &stubSubscriptionServiceForContract{plan: "free"},
		logger:              &contractTestLogger{},
	}
}

func dateIn(days int) time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, days)
}

// ---- entity ----

func TestTrainingContract_NewRenewal(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))

	renewal, err := current.NewRenewal(trainerId, entities.TrainerAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	assert.Equal(t, valueobjects.Pending, renewal.ContractStatus)
	assert.Equal(t, entities.InitiatedByTrainer, renewal.InitiatedBy)
	assert.Equal(t, current.Id, *renewal.RenewedFromId)
	assert.True(t, renewal.IsRenewal())
	assert.Equal(t, dateIn(5).Format(utils.DateOnlyLayout), time.Time(renewal.StartDate).Format(utils.DateOnlyLayout))
	assert.Equal(t, clientId, renewal.RecipientId())

	byClient, err := current.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	assert.Equal(t, entities.InitiatedByClient, byClient.InitiatedBy)
	assert.Equal(t, trainerId, byClient.RecipientId())
}

func TestTrainingContract_NewRenewal_Rejections(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	end := dateIn(5).Format(utils.DateOnlyLayout)
	later := dateIn(60).Format(utils.DateOnlyLayout)

	pending := activeContractEnding(trainerId, clientId, dateIn(5))
	pending.ContractStatus = valueobjects.Pending
	_, err := pending.NewRenewal(trainerId, entities.TrainerAccount, later)
	assertAppErrorType(t, err, apperrors.ValidationError)

	noEnd := activeContractEnding(trainerId, clientId, dateIn(5))
	noEnd.EndDate = nil
	_, err = noEnd.NewRenewal(trainerId, entities.TrainerAccount, later)
	assertAppErrorType(t, err, apperrors.ValidationError)

	active := activeContractEnding(trainerId, clientId, dateIn(5))
	_, err = active.NewRenewal(uuid.New(), entities.TrainerAccount, later)
	assertAppErrorType(t, err, apperrors.ForbiddenError)
	_, err = active.NewRenewal(trainerId, entities.ClientAccount, later)
	assertAppErrorType(t, err, apperrors.ForbiddenError)

	_, err = active.NewRenewal(trainerId, entities.TrainerAccount, end)
	assertAppErrorType(t, err, apperrors.ValidationError)

	_, err = active.NewRenewal(trainerId, entities.TrainerAccount, "not-a-date")
	require.Error(t, err)
}

func TestTrainingContract_CompleteForRenewal(t *testing.T) {
	c := activeContractEnding(uuid.New(), uuid.New(), dateIn(3))
	assert.True(t, c.CompleteForRenewal())
	assert.Equal(t, valueobjects.Completed, c.ContractStatus)
	assert.False(t, c.CompleteForRenewal(), "only an active contract can be completed")
}

func assertAppErrorType(t *testing.T, err error, want apperrors.ErrorType) {
	t.Helper()
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, want, appErr.Type)
}

// ---- Renew ----

func TestTrainingContractService_Renew_CreatesRequestAndNotifiesOtherParty(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)

	dto, err := svc.Renew(context.Background(), &commands.RenewTrainingContractCommand{
		TrainingContractId: current.Id,
		EndDate:            dateIn(95).Format(utils.DateOnlyLayout),
	})
	require.NoError(t, err)
	require.Len(t, repo.created, 1)
	assert.Equal(t, current.Id, *dto.RenewedFromId)
	assert.Equal(t, "pending", dto.ContractStatus)

	require.Len(t, notif.silent, 2)
	assert.Equal(t, uuid.UUIDs{trainerId}, notif.silent[0].accountIds, "initiator syncs")
	assert.Equal(t, uuid.UUIDs{clientId}, notif.silent[1].accountIds, "recipient syncs even on app versions that ignore the push action")
	assert.Equal(t, []string{SyncTrainingContracts, SyncClients}, notif.silent[1].targets)

	require.Len(t, notif.pushes, 1)
	push := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{clientId}, push.AccountIds)
	assert.Equal(t, localization.KeyTrainingContractRenewalRequestedTitle, push.TitleKey)
	assert.Equal(t, []interface{}{"Marta Kos"}, push.BodyArgs, "client sees the trainer's name")
	assert.Equal(t, ActionOpenTrainingContract, push.Action)
	assert.Equal(t, repo.created[0].Id, *push.Id)
}

func TestTrainingContractService_Renew_ByClientNamesTheClientToTrainer(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}, notif)

	_, err := svc.Renew(context.Background(), &commands.RenewTrainingContractCommand{TrainingContractId: current.Id, EndDate: dateIn(40).Format(utils.DateOnlyLayout)})
	require.NoError(t, err)
	require.Len(t, notif.pushes, 1)
	assert.Equal(t, uuid.UUIDs{trainerId}, notif.pushes[0].AccountIds)
	assert.Equal(t, []interface{}{"Ana Horvat"}, notif.pushes[0].BodyArgs)
}

func TestTrainingContractService_Renew_Failures(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	trainer := &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}
	cmdFor := func(id uuid.UUID) *commands.RenewTrainingContractCommand {
		return &commands.RenewTrainingContractCommand{TrainingContractId: id, EndDate: dateIn(60).Format(utils.DateOnlyLayout)}
	}

	t.Run("already pending", func(t *testing.T) {
		current := activeContractEnding(trainerId, clientId, dateIn(5))
		repo := newRenewalContractRepo(current)
		repo.pendingRenew = true
		_, err := renewalService(repo, trainer, &pushRecorder{}).Renew(context.Background(), cmdFor(current.Id))
		assertAppErrorType(t, err, apperrors.ConflictError)
		assert.Empty(t, repo.created)
	})

	t.Run("pending check fails", func(t *testing.T) {
		current := activeContractEnding(trainerId, clientId, dateIn(5))
		repo := newRenewalContractRepo(current)
		repo.pendingErr = errFake
		_, err := renewalService(repo, trainer, &pushRecorder{}).Renew(context.Background(), cmdFor(current.Id))
		require.ErrorIs(t, err, errFake)
	})

	t.Run("not a party", func(t *testing.T) {
		current := activeContractEnding(trainerId, clientId, dateIn(5))
		repo := newRenewalContractRepo(current)
		_, err := renewalService(repo, &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, &pushRecorder{}).Renew(context.Background(), cmdFor(current.Id))
		assertAppErrorType(t, err, apperrors.ForbiddenError)
	})

	t.Run("unknown contract", func(t *testing.T) {
		repo := newRenewalContractRepo()
		_, err := renewalService(repo, trainer, &pushRecorder{}).Renew(context.Background(), cmdFor(uuid.New()))
		assertAppErrorType(t, err, apperrors.NotFoundError)
	})

	t.Run("current user fails", func(t *testing.T) {
		svc := renewalService(newRenewalContractRepo(), nil, &pushRecorder{})
		svc.currentUserService = &stubContractCurrentUserService{err: errFake}
		_, err := svc.Renew(context.Background(), cmdFor(uuid.New()))
		require.Error(t, err)
	})
}

// ---- Accept a renewal ----

func TestTrainingContractService_AcceptRenewal_WaitsForCurrentTermAndSkipsClientLimit(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	previous := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal, err := previous.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)

	repo := newRenewalContractRepo(previous, renewal)
	repo.activeCount = 1000 // far above any plan limit
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	require.NoError(t, svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal.Id}))

	assert.Equal(t, valueobjects.Scheduled, renewal.ContractStatus, "the renewal waits for the current term")
	assert.Equal(t, valueobjects.Active, previous.ContractStatus, "the current term keeps running (#392)")
	assert.Equal(t, []*entities.TrainingContract{renewal}, repo.updated)
	assert.Empty(t, repo.updatedAll)
}

func TestTrainingContractService_AcceptRenewal_StartDateReachedTakesOverNow(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	previous := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal, err := previous.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	// The current term reached its end date before the expiration job ran.
	renewal.StartDate = valueobjects.ContractStartDate(dateIn(0))

	repo := newRenewalContractRepo(previous, renewal)
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	require.NoError(t, svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal.Id}))

	assert.Equal(t, valueobjects.Active, renewal.ContractStatus)
	assert.Equal(t, valueobjects.Completed, previous.ContractStatus)
	assert.Equal(t, []*entities.TrainingContract{previous, renewal}, repo.updatedAll, "both saved in one transaction")
	assert.Empty(t, repo.updated)
}

func TestTrainingContractService_AcceptRenewal_RefusedWhenPreviousWasCancelled(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	previous := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal, err := previous.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	previous.ContractStatus = valueobjects.Cancelled

	repo := newRenewalContractRepo(previous, renewal)
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	err = svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal.Id})
	assertAppErrorType(t, err, apperrors.ValidationError)
	assert.Equal(t, valueobjects.Pending, renewal.ContractStatus)
	assert.Empty(t, repo.updated)
	assert.Empty(t, repo.updatedAll)
}

func TestTrainingContractService_AcceptRenewal_AfterExpiryCountsAsNewClient(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	previous := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal, err := previous.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	previous.ContractStatus = valueobjects.Completed // expired before anyone answered

	t.Run("at the plan limit", func(t *testing.T) {
		repo := newRenewalContractRepo(previous, renewal)
		repo.activeCount = 1000
		svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})
		err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal.Id})
		assertAppErrorType(t, err, apperrors.ConflictError)
		assert.Empty(t, repo.updated)
	})

	t.Run("under the limit", func(t *testing.T) {
		repo := newRenewalContractRepo(previous, renewal)
		svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})
		require.NoError(t, svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal.Id}))
		assert.Equal(t, []*entities.TrainingContract{renewal}, repo.updated)
		assert.Empty(t, repo.updatedAll)
		assert.Equal(t, valueobjects.Completed, previous.ContractStatus)
	})
}

func TestTrainingContractService_Renew_ConcurrentRequestGetsConflict(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current)
	repo.createErr = errFake // unique index violation
	repo.pendingAfter = true // the other request's renewal now exists
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)

	_, err := svc.Renew(context.Background(), &commands.RenewTrainingContractCommand{TrainingContractId: current.Id, EndDate: dateIn(60).Format(utils.DateOnlyLayout)})
	assertAppErrorType(t, err, apperrors.ConflictError)
	assert.Empty(t, notif.pushes)

	repo.pendingAfter = false
	repo.pendingRenew = false
	_, err = svc.Renew(context.Background(), &commands.RenewTrainingContractCommand{TrainingContractId: current.Id, EndDate: dateIn(60).Format(utils.DateOnlyLayout)})
	require.ErrorIs(t, err, errFake, "a real failure is returned as is")
}

func TestTrainingContractService_AcceptRenewal_PreviousDeletedOrFailing(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	previous := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal, err := previous.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)

	repo := newRenewalContractRepo(renewal) // previous is gone
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})
	require.NoError(t, svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal.Id}))
	assert.Equal(t, []*entities.TrainingContract{renewal}, repo.updated)

	renewal2, err := previous.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	renewal2.StartDate = valueobjects.ContractStartDate(dateIn(0)) // takes over now, in one transaction
	repo2 := newRenewalContractRepo(previous, renewal2)
	repo2.updateAllErr = errFake
	svc2 := renewalService(repo2, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})
	require.ErrorIs(t, svc2.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: renewal2.Id}), errFake)
}

// ---- scheduled renewal (#392) ----

// scheduledRenewalOf returns an accepted renewal of current that waits for it to end.
func scheduledRenewalOf(t *testing.T, current *entities.TrainingContract) *entities.TrainingContract {
	t.Helper()
	renewal, err := current.NewRenewal(current.ClientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	require.NoError(t, renewal.AcceptRenewal(current.TrainerId, entities.TrainerAccount))
	// The repository preloads both parties; copy them as GetById would.
	renewal.Trainer, renewal.Client = current.Trainer, current.Client
	return renewal
}

func TestTrainingContract_ScheduledRenewalLifecycle(t *testing.T) {
	current := activeContractEnding(uuid.New(), uuid.New(), dateIn(5))
	renewal := scheduledRenewalOf(t, current)
	assert.Equal(t, valueobjects.Scheduled, renewal.ContractStatus)

	require.NoError(t, renewal.Activate())
	assert.Equal(t, valueobjects.Active, renewal.ContractStatus)
	assertAppErrorType(t, renewal.Activate(), apperrors.ValidationError)

	// Either party can call off a scheduled renewal; outsiders can't.
	other := scheduledRenewalOf(t, current)
	assertAppErrorType(t, other.Cancel(uuid.New(), entities.ClientAccount), apperrors.ForbiddenError)
	require.NoError(t, other.Cancel(current.ClientId, entities.ClientAccount))
	assert.Equal(t, valueobjects.Cancelled, other.ContractStatus)

	pending, err := current.NewRenewal(current.ClientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	assertAppErrorType(t, pending.AcceptRenewal(current.ClientId, entities.ClientAccount), apperrors.ForbiddenError)
}

func TestTrainingContractService_ScheduledRenewalBlocksRenewAndEndDateChange(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	repo := newRenewalContractRepo(current, scheduledRenewalOf(t, current))
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	_, err := svc.Renew(context.Background(), &commands.RenewTrainingContractCommand{TrainingContractId: current.Id, EndDate: dateIn(200).Format(utils.DateOnlyLayout)})
	assertAppErrorMessage(t, err, apperrors.ConflictError, "contract_renewal_already_scheduled")
	assert.Empty(t, repo.created)

	_, err = svc.ChangeEndDate(context.Background(), &commands.ChangeTrainingContractEndDateCommand{TrainingContractId: current.Id, EndDate: dateIn(30).Format(utils.DateOnlyLayout)})
	assertAppErrorMessage(t, err, apperrors.ConflictError, "contract_end_date_change_renewal_scheduled")
	assert.Empty(t, repo.updated)
}

func TestTrainingContractService_Cancel_EndsContractAndItsScheduledRenewal(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal := scheduledRenewalOf(t, current)
	repo := newRenewalContractRepo(current, renewal)
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	require.NoError(t, svc.Cancel(context.Background(), &commands.CancelTrainingContractCommand{TrainingContractId: current.Id}))

	assert.Equal(t, valueobjects.Cancelled, current.ContractStatus)
	assert.Equal(t, valueobjects.Cancelled, renewal.ContractStatus, "the renewal must not start after the relationship ended")
	assert.Equal(t, []*entities.TrainingContract{current, renewal}, repo.updatedAll, "both saved in one transaction")
	assert.Empty(t, repo.updated)
}

func TestTrainingContractService_Cancel_LeavesPendingRenewalAlone(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	pending, err := current.NewRenewal(clientId, entities.ClientAccount, dateIn(95).Format(utils.DateOnlyLayout))
	require.NoError(t, err)
	repo := newRenewalContractRepo(current, pending)
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	require.NoError(t, svc.Cancel(context.Background(), &commands.CancelTrainingContractCommand{TrainingContractId: current.Id}))

	assert.Equal(t, valueobjects.Pending, pending.ContractStatus)
	assert.Equal(t, []*entities.TrainingContract{current}, repo.updated)
}

func TestTrainingContractService_Cancel_ScheduledRenewalKeepsCurrentContract(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal := scheduledRenewalOf(t, current)
	repo := newRenewalContractRepo(current, renewal)
	notif := &pushRecorder{}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, notif)

	require.NoError(t, svc.Cancel(context.Background(), &commands.CancelTrainingContractCommand{TrainingContractId: renewal.Id}))

	assert.Equal(t, valueobjects.Cancelled, renewal.ContractStatus)
	assert.Equal(t, valueobjects.Active, current.ContractStatus, "the current term runs to its end")
	assert.Equal(t, []*entities.TrainingContract{renewal}, repo.updated)

	require.Len(t, notif.silent, 1)
	assert.ElementsMatch(t, uuid.UUIDs{clientId, trainerId}, notif.silent[0].accountIds)
	require.Len(t, notif.pushes, 1)
	push := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{clientId}, push.AccountIds, "the other party is told")
	assert.Equal(t, localization.KeyTrainingContractRenewalCancelledTitle, push.TitleKey)
	assert.Equal(t, localization.KeyTrainingContractRenewalCancelledBody, push.BodyKey)
	assert.Equal(t, []interface{}{"Marta Kos", dateIn(5).Format(utils.DateOnlyLayout)}, push.BodyArgs)
}

func TestTrainingContractService_GetPaginated_AttachesOpenRenewal(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	current := activeContractEnding(trainerId, clientId, dateIn(5))
	renewal := scheduledRenewalOf(t, current)
	other := activeContractEnding(trainerId, uuid.New(), dateIn(40))
	repo := newRenewalContractRepo(current, renewal, other)
	repo.paginated = []entities.TrainingContract{*current, *renewal, *other}
	svc := renewalService(repo, &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}, &pushRecorder{})

	page, err := svc.GetPaginated(context.Background(), 1, 10, "", "")
	require.NoError(t, err)
	require.Len(t, page.Items, 3)

	require.NotNil(t, page.Items[0].Renewal)
	assert.Equal(t, renewal.Id, page.Items[0].Renewal.Id)
	assert.Equal(t, "scheduled", page.Items[0].Renewal.ContractStatus)
	assert.Equal(t, dateIn(95).Format(utils.DateOnlyLayout), page.Items[0].Renewal.EndDate)
	assert.Equal(t, "scheduled", page.Items[1].ContractStatus)
	assert.Nil(t, page.Items[1].Renewal, "only a running contract carries its renewal")
	assert.Nil(t, page.Items[2].Renewal)
}

func assertAppErrorMessage(t *testing.T, err error, want apperrors.ErrorType, message string) {
	t.Helper()
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, want, appErr.Type)
	assert.Equal(t, message, appErr.Message)
}

// ---- reminders ----

func TestContractEndingReminders_SevenDaysAndTomorrowToBothParties(t *testing.T) {
	now := time.Date(2026, 11, 14, 9, 30, 0, 0, time.UTC)
	trainerId, clientId := uuid.New(), uuid.New()
	inSeven := repositories.EndingContractRow{
		ContractId: uuid.New(), TrainerId: trainerId, ClientId: clientId,
		EndDate:         time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC),
		ClientFirstName: "Ana", ClientLastName: "Horvat", TrainerFirstName: "Marta", TrainerLastName: "Kos",
	}
	tomorrow := inSeven
	tomorrow.ContractId = uuid.New()
	tomorrow.EndDate = time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	today := inSeven
	today.ContractId = uuid.New()
	today.EndDate = time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)

	retention := &fakeRetentionRepo{ending: []repositories.EndingContractRow{inSeven, tomorrow, today}}
	store := newMemoryNotificationStore()
	notif := &pushRecorder{}
	svc := NewContractEndingReminderService(retention, store, notif, &testLogger{})
	svc.now = fixedNow(now)

	result, err := svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &ContractEndingReminderResult{ScannedContracts: 3, Notified: 4}, result)
	assert.Equal(t, time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC), retention.endingArg[0])
	assert.Equal(t, time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC), retention.endingArg[1])

	require.Len(t, notif.pushes, 4)
	trainer7, client7, trainer1 := notif.pushes[0], notif.pushes[1], notif.pushes[2]
	assert.Equal(t, uuid.UUIDs{trainerId}, trainer7.AccountIds)
	assert.Equal(t, localization.KeyContractEndingBodyDays, trainer7.BodyKey)
	assert.Equal(t, []interface{}{"Ana Horvat", 7}, trainer7.BodyArgs)
	assert.Equal(t, []interface{}{"Marta Kos", 7}, client7.BodyArgs)
	assert.Equal(t, valueobjects.NotificationContractEnding, trainer7.Type)
	assert.Equal(t, ActionOpenTrainingContract, trainer7.Action)
	assert.Equal(t, inSeven.ContractId, *trainer7.Id)
	assert.Equal(t, localization.KeyContractEndingBodyTomorrow, trainer1.BodyKey)
	assert.Equal(t, []interface{}{"Ana Horvat"}, trainer1.BodyArgs)

	again, err := svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, again.Notified, "each stage is sent once")
}

func TestContractEndingReminders_ShortContractGetsActualDayCount(t *testing.T) {
	now := time.Date(2026, 11, 14, 9, 30, 0, 0, time.UTC)
	row := repositories.EndingContractRow{ContractId: uuid.New(), TrainerId: uuid.New(), ClientId: uuid.New(), EndDate: time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)}
	notif := &pushRecorder{}
	store := newMemoryNotificationStore()
	svc := NewContractEndingReminderService(&fakeRetentionRepo{ending: []repositories.EndingContractRow{row}}, store, notif, &testLogger{})
	svc.now = fixedNow(now)

	_, err := svc.SendReminders(context.Background())
	require.NoError(t, err)
	require.Len(t, notif.pushes, 2)
	assert.Equal(t, 3, notif.pushes[0].BodyArgs[1])

	// Two days later the same contract is one day out: the second stage fires.
	svc.now = fixedNow(now.AddDate(0, 0, 2))
	_, err = svc.SendReminders(context.Background())
	require.NoError(t, err)
	require.Len(t, notif.pushes, 4)
	assert.Equal(t, localization.KeyContractEndingBodyTomorrow, notif.pushes[2].BodyKey)
}

func TestContractEndingReminders_Errors(t *testing.T) {
	svc := NewContractEndingReminderService(&fakeRetentionRepo{err: errFake}, newMemoryNotificationStore(), &pushRecorder{}, &testLogger{})
	_, err := svc.SendReminders(context.Background())
	require.ErrorIs(t, err, errFake)

	row := repositories.EndingContractRow{ContractId: uuid.New(), TrainerId: uuid.New(), ClientId: uuid.New(), EndDate: time.Now().UTC().AddDate(0, 0, 3)}
	notif := &pushRecorder{pushErr: errFake}
	svc = NewContractEndingReminderService(&fakeRetentionRepo{ending: []repositories.EndingContractRow{row}}, newMemoryNotificationStore(), notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)

	store := newMemoryNotificationStore()
	store.err = errFake
	svc = NewContractEndingReminderService(&fakeRetentionRepo{ending: []repositories.EndingContractRow{row}}, store, &pushRecorder{}, &testLogger{})
	result, err = svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)
}

func TestContractEndingReminders_FailedPushIsRetried(t *testing.T) {
	now := time.Date(2026, 11, 14, 9, 30, 0, 0, time.UTC)
	row := repositories.EndingContractRow{ContractId: uuid.New(), TrainerId: uuid.New(), ClientId: uuid.New(), EndDate: time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)}
	store := newMemoryNotificationStore()
	notif := &pushRecorder{pushErr: errFake}
	svc := NewContractEndingReminderService(&fakeRetentionRepo{ending: []repositories.EndingContractRow{row}}, store, notif, &testLogger{})
	svc.now = fixedNow(now)

	result, err := svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)
	assert.Empty(t, store.deliveries, "claims released after the failure")

	notif.pushErr = nil
	result, err = svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, result.Notified, "both parties get it on the retry")
}

func TestContractEndingReminders_NoDeviceIsNotCounted(t *testing.T) {
	row := repositories.EndingContractRow{ContractId: uuid.New(), TrainerId: uuid.New(), ClientId: uuid.New(), EndDate: time.Now().UTC().AddDate(0, 0, 3)}
	svc := NewContractEndingReminderService(&fakeRetentionRepo{ending: []repositories.EndingContractRow{row}}, newMemoryNotificationStore(), &pushRecorder{noDevice: true}, &testLogger{})
	result, err := svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)
}
