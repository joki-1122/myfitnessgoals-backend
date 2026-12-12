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

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

// --- Account repository stub (test-send resolution) ---

type adminJobsAccountRepoStub struct {
	byID    map[uuid.UUID]*entities.Account
	byEmail map[string]*entities.Account
	tokens  map[uuid.UUID][]repositories.FcmTokenInfo

	getByIDErr    error
	getByEmailErr error
	getTokensErr  error
}

func (r *adminJobsAccountRepoStub) GetAccountById(_ context.Context, id uuid.UUID) (*entities.Account, error) {
	if r.getByIDErr != nil {
		return nil, r.getByIDErr
	}
	return r.byID[id], nil
}

func (r *adminJobsAccountRepoStub) GetAccountByEmail(_ context.Context, email string) (*entities.Account, error) {
	if r.getByEmailErr != nil {
		return nil, r.getByEmailErr
	}
	if acc, ok := r.byEmail[email]; ok {
		return acc, nil
	}
	return nil, apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "user_not_found")
}

func (r *adminJobsAccountRepoStub) GetFcmTokensByIds(_ context.Context, ids []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	if r.getTokensErr != nil {
		return nil, r.getTokensErr
	}
	var out []repositories.FcmTokenInfo
	for _, id := range ids {
		out = append(out, r.tokens[id]...)
	}
	return out, nil
}

// Unused AccountRepository methods — satisfy the interface.
func (r *adminJobsAccountRepoStub) Create(_ context.Context, _ *entities.Account) error { return nil }
func (r *adminJobsAccountRepoStub) Update(_ context.Context, _ *entities.Account) error { return nil }
func (r *adminJobsAccountRepoStub) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}
func (r *adminJobsAccountRepoStub) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}
func (r *adminJobsAccountRepoStub) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}
func (r *adminJobsAccountRepoStub) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}
func (r *adminJobsAccountRepoStub) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}
func (r *adminJobsAccountRepoStub) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}
func (r *adminJobsAccountRepoStub) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}
func (r *adminJobsAccountRepoStub) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}
func (r *adminJobsAccountRepoStub) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}
func (r *adminJobsAccountRepoStub) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}
func (r *adminJobsAccountRepoStub) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (r *adminJobsAccountRepoStub) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *adminJobsAccountRepoStub) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *adminJobsAccountRepoStub) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

// --- Notification stub capturing test-send pushes ---

type adminJobsNotificationStub struct {
	calls       []pushSyncRecord
	pushSyncErr error
}

func (n *adminJobsNotificationStub) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}

func (n *adminJobsNotificationStub) PushSync(_ context.Context, accountIDs uuid.UUIDs, titleKey, bodyKey string, syncTargets ...string) error {
	n.calls = append(n.calls, pushSyncRecord{
		accountIDs:  append([]uuid.UUID(nil), accountIDs...),
		titleKey:    titleKey,
		bodyKey:     bodyKey,
		syncTargets: append([]string(nil), syncTargets...),
	})
	return n.pushSyncErr
}

func (n *adminJobsNotificationStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (n *adminJobsNotificationStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}
func (n *adminJobsNotificationStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (n *adminJobsNotificationStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error { return nil }

// --- Builder wiring real underlying services around stubs ---

type adminJobsTestDeps struct {
	subReminder     *subscriptionReminderRepoStub
	analytics       *measurementReminderAnalyticsRepoStub
	sessionReminder *programRepoStub
	trainer         *activationCampaignTrainerRepoStub
	contractRepo    *expirationContractRepoStub
	accounts        *adminJobsAccountRepoStub
	notif           *adminJobsNotificationStub
}

func newAdminJobsServiceForTest(d *adminJobsTestDeps) *AdminJobsService {
	logger := &testLogger{}

	subSvc := NewSubscriptionReminderService(d.subReminder, d.notif, logger)
	weeklySvc := NewWeeklyMeasurementReminderService(d.analytics, d.notif, logger)
	sessionSvc := NewSessionReminderService(d.sessionReminder, d.notif, logger)
	portfolioSvc := NewPortfolioActivationCampaignService(d.trainer, d.notif, logger)
	contractSvc := NewContractExpirationService(d.contractRepo, d.notif, &noopDashboardCache{}, nil, logger)

	return NewAdminJobs(subSvc, weeklySvc, sessionSvc, portfolioSvc, contractSvc, d.notif, d.accounts, logger)
}

func newAdminJobsTestDeps() *adminJobsTestDeps {
	return &adminJobsTestDeps{
		subReminder:     &subscriptionReminderRepoStub{},
		analytics:       &measurementReminderAnalyticsRepoStub{},
		sessionReminder: &programRepoStub{},
		trainer:         &activationCampaignTrainerRepoStub{},
		contractRepo:    &expirationContractRepoStub{},
		accounts:        &adminJobsAccountRepoStub{},
		notif:           &adminJobsNotificationStub{},
	}
}

// --- Run* delegation tests ---

func TestAdminJobsService_RunSubscriptionReminders_Delegates(t *testing.T) {
	deps := newAdminJobsTestDeps()
	deps.subReminder.subscriptions = []*entities.Subscription{
		newReminderSubscription(uuid.New()),
		newReminderSubscription(uuid.New()),
	}
	svc := newAdminJobsServiceForTest(deps)

	result, err := svc.RunSubscriptionReminders(context.Background(), "admin@example.com")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.Scanned)
	assert.Equal(t, 2, result.Notified)
	assert.Equal(t, 0, result.Failed)
	assert.Equal(t, 1, deps.subReminder.listCalls)
}

func TestAdminJobsService_RunWeeklyMeasurementReminders_Delegates(t *testing.T) {
	deps := newAdminJobsTestDeps()
	deps.analytics.clientIDs = []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	svc := newAdminJobsServiceForTest(deps)

	result, err := svc.RunWeeklyMeasurementReminders(context.Background(), "admin@example.com")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 3, result.ScannedClients)
	assert.Equal(t, 3, result.EligibleClients)
	assert.Equal(t, 3, result.NotifiedClients)
}

func TestAdminJobsService_RunSessionReminders_Delegates(t *testing.T) {
	deps := newAdminJobsTestDeps()
	deps.sessionReminder.remindSessions = []entities.ScheduledSession{
		{Id: uuid.New(), ClientId: uuid.New()},
		{Id: uuid.New(), ClientId: uuid.New()},
	}
	svc := newAdminJobsServiceForTest(deps)

	result, err := svc.RunSessionReminders(context.Background(), "admin@example.com")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.ScannedSessions)
	assert.Equal(t, 2, result.NotifiedSessions)
}

func TestAdminJobsService_RunPortfolioActivationCampaign_Delegates(t *testing.T) {
	deps := newAdminJobsTestDeps()
	deps.trainer.trainerIDs = []uuid.UUID{uuid.New()}
	svc := newAdminJobsServiceForTest(deps)

	result, err := svc.RunPortfolioActivationCampaign(context.Background(), "admin@example.com")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.ScannedTrainers)
	assert.Equal(t, 1, result.EligibleTrainers)
	assert.Equal(t, 1, result.NotifiedTrainers)
}

func TestAdminJobsService_RunContractExpiration_Delegates(t *testing.T) {
	deps := newAdminJobsTestDeps()
	deps.contractRepo.contracts = []entities.TrainingContract{
		makeActiveContract(),
		makeActiveContract(),
	}
	svc := newAdminJobsServiceForTest(deps)

	expired, err := svc.RunContractExpiration(context.Background(), "admin@example.com")

	require.NoError(t, err)
	assert.Equal(t, 2, expired)
	assert.Len(t, deps.contractRepo.updated, 2)
}

// --- SendTestSubscriptionReminder tests ---

func TestAdminJobsService_SendTestSubscriptionReminder(t *testing.T) {
	accountID := uuid.New()
	emailAccountID := uuid.New()
	const email = "qa@example.com"

	boolPtr := func(v bool) *bool { return &v }

	tests := []struct {
		name                string
		accountRef          string
		setup               func(*adminJobsTestDeps)
		wantErr             bool
		wantNotFound        bool
		wantPushAttempted   bool
		wantAccountID       uuid.UUID
		wantTokenRegistered *bool
	}{
		{
			name:       "resolves by UUID and sends",
			accountRef: accountID.String(),
			setup: func(d *adminJobsTestDeps) {
				d.accounts.byID = map[uuid.UUID]*entities.Account{
					accountID: {Id: accountID},
				}
				d.accounts.tokens = map[uuid.UUID][]repositories.FcmTokenInfo{
					accountID: {{Token: "tok-1"}},
				}
			},
			wantAccountID:       accountID,
			wantTokenRegistered: boolPtr(true),
		},
		{
			name:       "resolves by email and sends",
			accountRef: email,
			setup: func(d *adminJobsTestDeps) {
				d.accounts.byEmail = map[string]*entities.Account{
					email: {Id: emailAccountID},
				}
			},
			wantAccountID:       emailAccountID,
			wantTokenRegistered: boolPtr(false),
		},
		{
			name:       "token check failure sends anyway with unknown token status",
			accountRef: accountID.String(),
			setup: func(d *adminJobsTestDeps) {
				d.accounts.byID = map[uuid.UUID]*entities.Account{
					accountID: {Id: accountID},
				}
				d.accounts.getTokensErr = errors.New("db down")
			},
			wantAccountID:       accountID,
			wantTokenRegistered: nil,
		},
		{
			name:         "email not found returns not-found error",
			accountRef:   "missing@example.com",
			setup:        func(d *adminJobsTestDeps) {},
			wantErr:      true,
			wantNotFound: true,
		},
		{
			name:         "unknown UUID returns not-found error",
			accountRef:   uuid.New().String(),
			setup:        func(d *adminJobsTestDeps) {},
			wantErr:      true,
			wantNotFound: true,
		},
		{
			name:       "push failure returns wrapped error",
			accountRef: accountID.String(),
			setup: func(d *adminJobsTestDeps) {
				d.accounts.byID = map[uuid.UUID]*entities.Account{
					accountID: {Id: accountID},
				}
				d.notif.pushSyncErr = errors.New("fcm unavailable")
			},
			wantErr:           true,
			wantPushAttempted: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := newAdminJobsTestDeps()
			tt.setup(deps)
			svc := newAdminJobsServiceForTest(deps)

			result, err := svc.SendTestSubscriptionReminder(context.Background(), "admin@example.com", tt.accountRef)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
				if tt.wantPushAttempted {
					assert.Len(t, deps.notif.calls, 1)
					assert.ErrorIs(t, err, deps.notif.pushSyncErr)
				} else {
					assert.Empty(t, deps.notif.calls)
				}
				if tt.wantNotFound {
					var appErr *apperrors.AppError
					require.ErrorAs(t, err, &appErr)
					assert.Equal(t, apperrors.NotFoundError, appErr.Type)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tt.wantAccountID, result.AccountID)
			assert.True(t, result.Sent)
			assert.Equal(t, tt.wantTokenRegistered, result.TokenRegistered)

			require.Len(t, deps.notif.calls, 1)
			call := deps.notif.calls[0]
			assert.Equal(t, []uuid.UUID{tt.wantAccountID}, call.accountIDs)
			assert.Equal(t, localization.KeySubscriptionExpiringTitle, call.titleKey)
			assert.Equal(t, localization.KeySubscriptionExpiringBody, call.bodyKey)
			assert.Equal(t, []string{SyncTrainers}, call.syncTargets)
		})
	}
}

func (n *adminJobsNotificationStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *adminJobsNotificationStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
