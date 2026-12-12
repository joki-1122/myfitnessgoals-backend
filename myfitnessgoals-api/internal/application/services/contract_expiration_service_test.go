package services

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Stubs ---

type expirationContractRepoStub struct {
	contracts []entities.TrainingContract
	queryErr  error
	updateErr error
	updated   []*entities.TrainingContract
	// renewals are open renewals by the id of the contract they continue.
	renewals   map[uuid.UUID]*entities.TrainingContract
	renewalErr error
	updatedAll []*entities.TrainingContract
}

func (r *expirationContractRepoStub) Create(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}
func (r *expirationContractRepoStub) SyncTrainerTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}
func (r *expirationContractRepoStub) SyncClientTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}
func (r *expirationContractRepoStub) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}
func (r *expirationContractRepoStub) Update(_ context.Context, c *entities.TrainingContract) error {
	r.updated = append(r.updated, c)
	return r.updateErr
}
func (r *expirationContractRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _, _ string) ([]entities.TrainingContract, int64, error) {
	return nil, 0, nil
}
func (r *expirationContractRepoStub) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}
func (r *expirationContractRepoStub) HasActiveContract(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}
func (r *expirationContractRepoStub) GetExpiredActiveContracts(_ context.Context) ([]entities.TrainingContract, error) {
	return r.contracts, r.queryErr
}

func (r *expirationContractRepoStub) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

// mockExpirationNotifSvc captures notification calls
type mockExpirationNotifSvc struct {
	silentSyncCalls int
	pushSyncCalls   int
	silentSyncErr   error
	pushSyncErr     error
}

func (m *mockExpirationNotifSvc) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	m.silentSyncCalls++
	return m.silentSyncErr
}
func (m *mockExpirationNotifSvc) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	m.pushSyncCalls++
	return m.pushSyncErr
}
func (m *mockExpirationNotifSvc) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (m *mockExpirationNotifSvc) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}
func (m *mockExpirationNotifSvc) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (m *mockExpirationNotifSvc) LogoutSync(_ context.Context, _ uuid.UUIDs) error { return nil }

type expirationSubscriptionServiceStub struct {
	stubSubscriptionServiceForContract
	invalidated []uuid.UUID
}

func (s *expirationSubscriptionServiceStub) InvalidateSubscriptionCache(_ context.Context, trainerID uuid.UUID) {
	s.invalidated = append(s.invalidated, trainerID)
}

// test logger
type expirationTestLogger struct{}

func (l *expirationTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *expirationTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *expirationTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *expirationTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *expirationTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *expirationTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *expirationTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *expirationTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *expirationTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Helpers ---

func makeActiveContract() entities.TrainingContract {
	return entities.TrainingContract{
		Id:             uuid.New(),
		ClientId:       uuid.New(),
		TrainerId:      uuid.New(),
		ContractStatus: valueobjects.Active,
	}
}

// --- Tests ---

func TestContractExpirationService_HappyPath(t *testing.T) {
	c1 := makeActiveContract()
	c2 := makeActiveContract()

	repo := &expirationContractRepoStub{contracts: []entities.TrainingContract{c1, c2}}
	notif := &mockExpirationNotifSvc{}

	subscriptions := &expirationSubscriptionServiceStub{}
	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, subscriptions, &expirationTestLogger{})
	count, err := svc.ExpireContracts(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.Len(t, repo.updated, 2)
	assert.Equal(t, valueobjects.Completed, repo.updated[0].ContractStatus)
	assert.Equal(t, valueobjects.Completed, repo.updated[1].ContractStatus)
	// 2 contracts × (1 silent + 1 push) = 4 total
	assert.Equal(t, 2, notif.silentSyncCalls)
	assert.Equal(t, 2, notif.pushSyncCalls)
	assert.ElementsMatch(t, []uuid.UUID{c1.TrainerId, c2.TrainerId}, subscriptions.invalidated)
}

func TestContractExpirationService_NoExpiredContracts(t *testing.T) {
	repo := &expirationContractRepoStub{contracts: nil}
	notif := &mockExpirationNotifSvc{}

	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})
	count, err := svc.ExpireContracts(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 0, count)
	assert.Equal(t, 0, notif.silentSyncCalls)
	assert.Equal(t, 0, notif.pushSyncCalls)
}

func TestContractExpirationService_RepositoryQueryError(t *testing.T) {
	dbErr := errors.New("db connection lost")
	repo := &expirationContractRepoStub{queryErr: dbErr}
	notif := &mockExpirationNotifSvc{}

	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})
	count, err := svc.ExpireContracts(context.Background())

	require.Error(t, err)
	assert.Equal(t, 0, count)
	assert.Equal(t, 0, notif.silentSyncCalls)
}

func TestContractExpirationService_SingleUpdateFails_ContinuesToNext(t *testing.T) {
	c1 := makeActiveContract()
	c2 := makeActiveContract()

	repo := &expirationContractRepoStub{
		contracts: []entities.TrainingContract{c1, c2},
		updateErr: errors.New("write error"),
	}
	notif := &mockExpirationNotifSvc{}

	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})
	count, err := svc.ExpireContracts(context.Background())

	require.NoError(t, err)
	// Both updates fail (same error on every call), so count is 0
	assert.Equal(t, 0, count)
}

func TestContractExpirationService_NotificationFailure_DoesNotBlock(t *testing.T) {
	c1 := makeActiveContract()

	repo := &expirationContractRepoStub{contracts: []entities.TrainingContract{c1}}
	notif := &mockExpirationNotifSvc{
		silentSyncErr: errors.New("FCM error"),
		pushSyncErr:   errors.New("FCM error"),
	}

	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})
	count, err := svc.ExpireContracts(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Len(t, repo.updated, 1)
	assert.Equal(t, valueobjects.Completed, repo.updated[0].ContractStatus)
}

func TestContractExpirationService_EntityValidationFailure_SkipsContract(t *testing.T) {
	// Contract already completed — Expire() should fail validation
	c1 := entities.TrainingContract{
		Id:             uuid.New(),
		ClientId:       uuid.New(),
		TrainerId:      uuid.New(),
		ContractStatus: valueobjects.Completed,
	}
	c2 := makeActiveContract()

	repo := &expirationContractRepoStub{contracts: []entities.TrainingContract{c1, c2}}
	notif := &mockExpirationNotifSvc{}

	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})
	count, err := svc.ExpireContracts(context.Background())

	require.NoError(t, err)
	// Only c2 should be expired; c1 skipped due to validation failure
	assert.Equal(t, 1, count)
	assert.Len(t, repo.updated, 1)
	assert.Equal(t, c2.Id, repo.updated[0].Id)
	assert.Equal(t, 1, notif.silentSyncCalls)
	assert.Equal(t, 1, notif.pushSyncCalls)
}

func (m *mockExpirationNotifSvc) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *mockExpirationNotifSvc) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

func (r *expirationContractRepoStub) GetOpenRenewal(_ context.Context, id uuid.UUID) (*entities.TrainingContract, error) {
	if r.renewalErr != nil {
		return nil, r.renewalErr
	}
	return r.renewals[id], nil
}

func (r *expirationContractRepoStub) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *expirationContractRepoStub) UpdateAll(_ context.Context, contracts ...*entities.TrainingContract) error {
	r.updatedAll = append(r.updatedAll, contracts...)
	return r.updateErr
}

func TestContractExpirationService_ScheduledRenewalTakesOverWithoutExpiredPush(t *testing.T) {
	ending := makeActiveContract()
	renewedFrom := ending.Id
	renewal := &entities.TrainingContract{
		Id:             uuid.New(),
		ClientId:       ending.ClientId,
		TrainerId:      ending.TrainerId,
		ContractStatus: valueobjects.Scheduled,
		RenewedFromId:  &renewedFrom,
	}
	plain := makeActiveContract()

	repo := &expirationContractRepoStub{
		contracts: []entities.TrainingContract{ending, plain},
		renewals:  map[uuid.UUID]*entities.TrainingContract{ending.Id: renewal},
	}
	notif := &mockExpirationNotifSvc{}
	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})

	count, err := svc.ExpireContracts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	require.Len(t, repo.updatedAll, 2, "ending contract and its renewal saved together")
	assert.Equal(t, ending.Id, repo.updatedAll[0].Id)
	assert.Equal(t, valueobjects.Completed, repo.updatedAll[0].ContractStatus)
	assert.Equal(t, valueobjects.Active, renewal.ContractStatus)

	require.Len(t, repo.updated, 1)
	assert.Equal(t, plain.Id, repo.updated[0].Id)
	assert.Equal(t, 2, notif.silentSyncCalls, "both contracts sync")
	assert.Equal(t, 1, notif.pushSyncCalls, "only the contract that really ended sends the expired push")
}

func TestContractExpirationService_PendingRenewalDoesNotTakeOver(t *testing.T) {
	ending := makeActiveContract()
	renewedFrom := ending.Id
	pending := &entities.TrainingContract{Id: uuid.New(), ContractStatus: valueobjects.Pending, RenewedFromId: &renewedFrom}

	repo := &expirationContractRepoStub{
		contracts: []entities.TrainingContract{ending},
		renewals:  map[uuid.UUID]*entities.TrainingContract{ending.Id: pending},
	}
	svc := NewContractExpirationService(repo, &mockExpirationNotifSvc{}, &noopDashboardCache{}, nil, &expirationTestLogger{})

	count, err := svc.ExpireContracts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, valueobjects.Pending, pending.ContractStatus)
	assert.Empty(t, repo.updatedAll)
	require.Len(t, repo.updated, 1)
}

func TestContractExpirationService_RenewalLookupFailureRetriesNextRun(t *testing.T) {
	repo := &expirationContractRepoStub{contracts: []entities.TrainingContract{makeActiveContract()}, renewalErr: assert.AnError}
	notif := &mockExpirationNotifSvc{}
	svc := NewContractExpirationService(repo, notif, &noopDashboardCache{}, nil, &expirationTestLogger{})

	count, err := svc.ExpireContracts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, count)
	assert.Empty(t, repo.updated)
	assert.Equal(t, 0, notif.pushSyncCalls)
}
