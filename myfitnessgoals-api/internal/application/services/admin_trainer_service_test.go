package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Stubs ---

type adminTrainerRepoStub struct {
	trainers                    []entities.Trainer
	total                       int64
	trainerByID                 *entities.Trainer
	getErr                      error
	countTotal                  int64
	countTotalErr               error
	countSince                  int64
	countSinceErr               error
	updatedTrainer              *entities.Trainer
	updateErr                   error
	touchInternalTrainersCalled bool
	touchInternalTrainersAt     time.Time
	touchInternalTrainersErr    error
}

func (s *adminTrainerRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (s *adminTrainerRepoStub) Create(_ context.Context, _ *entities.Trainer) error { return nil }

func (s *adminTrainerRepoStub) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (s *adminTrainerRepoStub) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.trainerByID, nil
}

func (s *adminTrainerRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	if s.getErr != nil {
		return nil, 0, s.getErr
	}
	return s.trainers, s.total, nil
}

func (s *adminTrainerRepoStub) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func (s *adminTrainerRepoStub) Update(_ context.Context, trainer *entities.Trainer) error {
	s.updatedTrainer = trainer
	return s.updateErr
}

func (s *adminTrainerRepoStub) TouchInternalTrainersUpdatedAt(_ context.Context, updatedAt time.Time) error {
	s.touchInternalTrainersCalled = true
	s.touchInternalTrainersAt = updatedAt
	return s.touchInternalTrainersErr
}

func (s *adminTrainerRepoStub) CountTotal(_ context.Context) (int64, error) {
	if s.countTotalErr != nil {
		return 0, s.countTotalErr
	}
	return s.countTotal, nil
}

func (s *adminTrainerRepoStub) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	if s.countSinceErr != nil {
		return 0, s.countSinceErr
	}
	return s.countSince, nil
}
func (s *adminTrainerRepoStub) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (s *adminTrainerRepoStub) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (s *adminTrainerRepoStub) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type adminAccountRepoStub struct {
	updateErr                   error
	freeAccessCount             int64
	freeAccessCountErr          error
	pendingVerificationCount    int64
	pendingVerificationCountErr error
	verifiedSinceCount          int64
	verifiedSinceCountErr       error
	updatedAccount              *entities.Account
	accountByID                 *entities.Account
	accountByEmail              *entities.Account
	getByIDErr                  error
	getByEmailErr               error
	activeAccountIDs            uuid.UUIDs
	activeAccountIDsErr         error
	getActiveAccountIDsCalled   bool
}

func (s *adminAccountRepoStub) Create(_ context.Context, _ *entities.Account) error { return nil }

func (s *adminAccountRepoStub) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	if s.getByEmailErr != nil {
		return nil, s.getByEmailErr
	}
	return s.accountByEmail, nil
}

func (s *adminAccountRepoStub) Update(_ context.Context, account *entities.Account) error {
	s.updatedAccount = account
	return s.updateErr
}

func (s *adminAccountRepoStub) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (s *adminAccountRepoStub) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	if s.getByIDErr != nil {
		return nil, s.getByIDErr
	}
	return s.accountByID, nil
}

func (s *adminAccountRepoStub) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (s *adminAccountRepoStub) GetActiveAccountIDs(_ context.Context) (uuid.UUIDs, error) {
	s.getActiveAccountIDsCalled = true
	if s.activeAccountIDsErr != nil {
		return nil, s.activeAccountIDsErr
	}
	return s.activeAccountIDs, nil
}

func (s *adminAccountRepoStub) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (s *adminAccountRepoStub) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (s *adminAccountRepoStub) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (s *adminAccountRepoStub) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (s *adminAccountRepoStub) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (s *adminAccountRepoStub) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (s *adminAccountRepoStub) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (s *adminAccountRepoStub) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (s *adminAccountRepoStub) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (s *adminAccountRepoStub) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (s *adminAccountRepoStub) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	if s.freeAccessCountErr != nil {
		return 0, s.freeAccessCountErr
	}
	return s.freeAccessCount, nil
}

func (s *adminAccountRepoStub) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	if s.pendingVerificationCountErr != nil {
		return 0, s.pendingVerificationCountErr
	}
	return s.pendingVerificationCount, nil
}

func (s *adminAccountRepoStub) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	if s.verifiedSinceCountErr != nil {
		return 0, s.verifiedSinceCountErr
	}
	return s.verifiedSinceCount, nil
}

type adminActionRepoStub struct {
	actions    []entities.AdminAction
	total      int64
	err        error
	lastAction *entities.AdminAction
}

func (s *adminActionRepoStub) Create(_ context.Context, action *entities.AdminAction) error {
	s.lastAction = action
	return s.err
}

func (s *adminActionRepoStub) GetPaginated(_ context.Context, _, _ int) ([]entities.AdminAction, int64, error) {
	if s.err != nil {
		return nil, 0, s.err
	}
	return s.actions, s.total, nil
}

type adminNotificationSvcStub struct {
	silentSyncIDs     uuid.UUIDs
	silentSyncTargets []string
}

func (s *adminNotificationSvcStub) SilentSync(_ context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	s.silentSyncIDs = accountIds
	s.silentSyncTargets = syncTargets
	return nil
}

func (s *adminNotificationSvcStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (s *adminNotificationSvcStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (s *adminNotificationSvcStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (s *adminNotificationSvcStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (s *adminNotificationSvcStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type adminSubscriptionRepoStub struct {
	subs     []*entities.Subscription
	subsErr  error
	stats    repositories.SubscriptionStats
	statsErr error
}

func (s *adminSubscriptionRepoStub) Create(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (s *adminSubscriptionRepoStub) Upsert(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (s *adminSubscriptionRepoStub) GetByID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) GetByStripeSubscriptionID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) GetByUserID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) GetLatestActiveByUserID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) Update(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (s *adminSubscriptionRepoStub) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func (s *adminSubscriptionRepoStub) ListByStatus(_ context.Context, _ entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) ListActiveSubscriptions(_ context.Context) ([]*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) GetActiveByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) GetLatestByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	if s.subsErr != nil {
		return nil, s.subsErr
	}
	return s.subs, nil
}

func (s *adminSubscriptionRepoStub) GetSubscriptionStats(_ context.Context) (repositories.SubscriptionStats, error) {
	if s.statsErr != nil {
		return repositories.SubscriptionStats{}, s.statsErr
	}
	return s.stats, nil
}

func (s *adminSubscriptionRepoStub) ListSubscriptionsForReminder(_ context.Context, _ int) ([]*entities.Subscription, error) {
	return nil, nil
}

func (s *adminSubscriptionRepoStub) MarkReminderSent(_ context.Context, _ uuid.UUID) error {
	return nil
}

type adminPaymentRepoStub struct {
	lastPayments map[uuid.UUID]time.Time
	err          error
}

func (s *adminPaymentRepoStub) Create(_ context.Context, _ *entities.Payment) error { return nil }

func (s *adminPaymentRepoStub) Upsert(_ context.Context, _ *entities.Payment) error { return nil }

func (s *adminPaymentRepoStub) GetByID(_ context.Context, _ uuid.UUID) (*entities.Payment, error) {
	return nil, nil
}

func (s *adminPaymentRepoStub) GetByStripePaymentID(_ context.Context, _ string) (*entities.Payment, error) {
	return nil, nil
}

func (s *adminPaymentRepoStub) GetByUserID(_ context.Context, _ string) ([]*entities.Payment, error) {
	return nil, nil
}

func (s *adminPaymentRepoStub) Update(_ context.Context, _ *entities.Payment) error { return nil }

func (s *adminPaymentRepoStub) ListByStatus(_ context.Context, _ entities.PaymentStatus) ([]*entities.Payment, error) {
	return nil, nil
}

func (s *adminPaymentRepoStub) GetQueuePaginated(_ context.Context, _, _ int, _ []string, _ string, _, _ *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	return nil, 0, nil
}

func (s *adminPaymentRepoStub) GetQueueItemByID(_ context.Context, _ uuid.UUID) (*repositories.PaymentQueueItem, error) {
	return nil, nil
}

func (s *adminPaymentRepoStub) GetByTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int, _ []string, _, _ *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	return nil, 0, nil
}

func (s *adminPaymentRepoStub) GetLastSucceededByUserIDs(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]time.Time, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.lastPayments, nil
}

type adminDeletionRepoStub struct {
	countByStatus      map[string]int64
	countByStatusErr   error
	staleInProgress    int64
	staleInProgressErr error
}

func (s *adminDeletionRepoStub) Create(_ context.Context, _ *entities.AccountDeletionRecord) error {
	return nil
}

func (s *adminDeletionRepoStub) UpdateStatus(_ context.Context, _ uuid.UUID, _, _, _ string, _ *time.Time) error {
	return nil
}

func (s *adminDeletionRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _, _ *time.Time) ([]entities.AccountDeletionRecord, int64, error) {
	return nil, 0, nil
}

func (s *adminDeletionRepoStub) CountByStatus(_ context.Context, status string) (int64, error) {
	if s.countByStatusErr != nil {
		return 0, s.countByStatusErr
	}
	return s.countByStatus[status], nil
}

func (s *adminDeletionRepoStub) CountStaleInProgress(_ context.Context, _ time.Duration) (int64, error) {
	if s.staleInProgressErr != nil {
		return 0, s.staleInProgressErr
	}
	return s.staleInProgress, nil
}

func (s *adminDeletionRepoStub) DeleteExpired(_ context.Context) (int64, error) { return 0, nil }

// --- Test Logger ---

type adminTrainerTestLogger struct {
	errorLogged bool
}

func (l *adminTrainerTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminTrainerTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminTrainerTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {
	l.errorLogged = true
}
func (l *adminTrainerTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminTrainerTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *adminTrainerTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *adminTrainerTestLogger) Error(_ string, _ ...zap.Field)                           { l.errorLogged = true }
func (l *adminTrainerTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *adminTrainerTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Test Helpers ---

func newAdminTestTrainer(id uuid.UUID, firstName, lastName string, account *entities.Account) entities.Trainer {
	return entities.Trainer{
		Id:        id,
		FirstName: firstName,
		LastName:  lastName,
		CreatedAt: time.Now().UTC().Add(-24 * time.Hour),
		UpdatedAt: time.Now().UTC(),
		Account:   account,
	}
}

func newAdminTestAccount(id uuid.UUID, hasFreeAccess bool) *entities.Account {
	return &entities.Account{
		Id:               id,
		Email:            valueobjects.Email("trainer@example.com"),
		IsEmailConfirmed: true,
		Type:             entities.TrainerAccount,
		HasFreeAccess:    hasFreeAccess,
		CreatedAt:        time.Now().UTC().Add(-48 * time.Hour),
		UpdatedAt:        time.Now().UTC(),
	}
}

func newAdminTestService(
	trainerRepo *adminTrainerRepoStub,
	accountRepo *adminAccountRepoStub,
	adminActionRepo *adminActionRepoStub,
	subscriptionRepo *adminSubscriptionRepoStub,
	paymentRepo *adminPaymentRepoStub,
	deletionRepo *adminDeletionRepoStub,
	notificationSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.AdminTrainerService {
	return newAdminTestServiceWithReferral(trainerRepo, accountRepo, adminActionRepo, subscriptionRepo, paymentRepo, deletionRepo, &adminReferralRepoStub{}, notificationSvc, logger)
}

func newAdminTestServiceWithReferral(
	trainerRepo *adminTrainerRepoStub,
	accountRepo *adminAccountRepoStub,
	adminActionRepo *adminActionRepoStub,
	subscriptionRepo *adminSubscriptionRepoStub,
	paymentRepo *adminPaymentRepoStub,
	deletionRepo *adminDeletionRepoStub,
	referralRepo repositories.ReferralRepository,
	notificationSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.AdminTrainerService {
	return NewAdminTrainer(
		trainerRepo,
		&adminProfileRepoStub{},
		accountRepo,
		adminActionRepo,
		subscriptionRepo,
		paymentRepo,
		deletionRepo,
		referralRepo,
		notificationSvc,
		logger,
	)
}

// adminProfileRepoStub is a minimal TrainerProfileRepository for admin trainer tests.
type adminProfileRepoStub struct {
	profile      *entities.TrainerProfile
	getErr       error
	updateErr    error
	updated      *entities.TrainerProfile
	created      *entities.TrainerProfile
	byTrainerIds map[uuid.UUID]*entities.TrainerProfile
}

func (s *adminProfileRepoStub) Create(_ context.Context, p *entities.TrainerProfile) error {
	s.created = p
	s.profile = p
	return nil
}

func (s *adminProfileRepoStub) Update(_ context.Context, p *entities.TrainerProfile) error {
	if s.updateErr != nil {
		return s.updateErr
	}
	s.updated = p
	s.profile = p
	return nil
}

func (s *adminProfileRepoStub) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.TrainerProfile, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.profile, nil
}

func (s *adminProfileRepoStub) GetBySlug(_ context.Context, _ string) (*entities.TrainerProfile, error) {
	return nil, nil
}

func (s *adminProfileRepoStub) GetPublishedByTrainerIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	return map[uuid.UUID]*entities.TrainerProfile{}, nil
}

func (s *adminProfileRepoStub) GetByTrainerIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	if s.byTrainerIds == nil {
		return map[uuid.UUID]*entities.TrainerProfile{}, nil
	}
	return s.byTrainerIds, nil
}

func (s *adminProfileRepoStub) SlugExists(_ context.Context, _ string, _ *uuid.UUID) (bool, error) {
	return false, nil
}

func (s *adminProfileRepoStub) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (s *adminProfileRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.TrainerProfile, error) {
	return nil, nil
}

// adminReferralRepoStub is a minimal ReferralRepository for admin trainer tests.
type adminReferralRepoStub struct {
	activeTrials    map[uuid.UUID]*entities.TrainerReferral
	activeTrialsErr error
}

func (s *adminReferralRepoStub) Create(_ context.Context, _ *entities.TrainerReferral) error {
	return nil
}

func (s *adminReferralRepoStub) GetActiveTrialByTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (*entities.TrainerReferral, error) {
	return nil, nil
}

func (s *adminReferralRepoStub) GetActiveTrialsByReferredTrainerIDs(_ context.Context, _ []uuid.UUID, _ time.Time) (map[uuid.UUID]*entities.TrainerReferral, error) {
	if s.activeTrialsErr != nil {
		return nil, s.activeTrialsErr
	}
	return s.activeTrials, nil
}

func (s *adminReferralRepoStub) GetLatestUnconvertedByReferredTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerReferral, error) {
	return nil, nil
}

func (s *adminReferralRepoStub) MarkConverted(_ context.Context, _ uuid.UUID, _ string, _ time.Time) error {
	return nil
}

func (s *adminReferralRepoStub) MarkExpired(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (s *adminReferralRepoStub) ExpireOverdueByAffiliateTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	return 0, nil
}

func (s *adminReferralRepoStub) GetByAffiliateTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int) ([]repositories.ReferralHistoryItem, int64, error) {
	return nil, 0, nil
}

func (s *adminReferralRepoStub) GetSummaryByAffiliateTrainerID(_ context.Context, _ uuid.UUID) (repositories.ReferralSummary, error) {
	return repositories.ReferralSummary{}, nil
}

// --- GetTrainersPaginated Tests ---

func TestAdminTrainerService_GetTrainersPaginated_Success(t *testing.T) {
	t.Run("returns trainers with subscriptions and payments", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()
		accountID := uuid.New()
		account := newAdminTestAccount(accountID, true)
		trainers := []entities.Trainer{newAdminTestTrainer(trainerID, "John", "Doe", account)}

		sub := &entities.Subscription{
			ID:     uuid.New(),
			UserID: trainerID,
			Plan:   "pro",
			Status: entities.SubscriptionStatusActive,
		}
		paymentTime := time.Now().UTC().Add(-1 * time.Hour)

		trainerRepo := &adminTrainerRepoStub{
			trainers: trainers,
			total:    1,
		}
		subRepo := &adminSubscriptionRepoStub{subs: []*entities.Subscription{sub}}
		payRepo := &adminPaymentRepoStub{lastPayments: map[uuid.UUID]time.Time{trainerID: paymentTime}}
		svc := newAdminTestService(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, subRepo, payRepo, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		result, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

		require.NoError(t, err)
		assert.Equal(t, 1, result.Page)
		assert.Equal(t, 10, result.PageSize)
		assert.Equal(t, int64(1), result.TotalItems)
		assert.Equal(t, 1, result.TotalPages)
		require.Len(t, result.Items, 1)
		assert.Equal(t, trainerID, result.Items[0].Id)
		assert.Equal(t, "John", result.Items[0].FirstName)
		assert.Equal(t, "Doe", result.Items[0].LastName)
		assert.True(t, result.Items[0].HasFreeAccess)
		assert.Equal(t, "trainer@example.com", result.Items[0].Email)
		require.NotNil(t, result.Items[0].Plan)
		assert.Equal(t, "pro", *result.Items[0].Plan)
		require.NotNil(t, result.Items[0].SubscriptionStatus)
		assert.Equal(t, "active", *result.Items[0].SubscriptionStatus)
		require.NotNil(t, result.Items[0].LastPaymentAt)
		assert.Equal(t, paymentTime, *result.Items[0].LastPaymentAt)
	})
}

func TestAdminTrainerService_GetTrainersPaginated_EmptyTrainers(t *testing.T) {
	t.Run("returns empty response when no trainers exist", func(t *testing.T) {
		ctx := context.Background()

		trainerRepo := &adminTrainerRepoStub{
			trainers: []entities.Trainer{},
			total:    0,
		}
		svc := newAdminTestService(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		result, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

		require.NoError(t, err)
		assert.Empty(t, result.Items)
		assert.Equal(t, int64(0), result.TotalItems)
		assert.Equal(t, 0, result.TotalPages)
	})
}

func TestAdminTrainerService_GetTrainersPaginated_RepoError(t *testing.T) {
	t.Run("returns error when trainer repo fails", func(t *testing.T) {
		ctx := context.Background()
		expectedErr := errors.New("database connection failed")

		trainerRepo := &adminTrainerRepoStub{getErr: expectedErr}
		svc := newAdminTestService(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		_, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
	})
}

// Bug 3: A trainer with no Stripe subscription but an active trial referral
// must show plan=pro / status=trialing in the admin dashboard, otherwise
// affiliate-referred trainers appear as if they had no plan at all.
func TestAdminTrainerService_GetTrainersPaginated_SurfacesActiveTrialReferralAsPro(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	trainers := []entities.Trainer{newAdminTestTrainer(trainerID, "Trial", "Tester", account)}
	trialEndsAt := time.Now().UTC().Add(15 * 24 * time.Hour)
	referral := &entities.TrainerReferral{
		ID:                 uuid.New(),
		AffiliateTrainerID: uuid.New(),
		ReferredTrainerID:  trainerID,
		Status:             entities.TrainerReferralStatusTrial,
		TrialStartedAt:     time.Now().UTC().Add(-15 * 24 * time.Hour),
		TrialEndsAt:        trialEndsAt,
	}

	trainerRepo := &adminTrainerRepoStub{trainers: trainers, total: 1}
	referralRepo := &adminReferralRepoStub{
		activeTrials: map[uuid.UUID]*entities.TrainerReferral{trainerID: referral},
	}
	svc := newAdminTestServiceWithReferral(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, referralRepo, nil, &adminTrainerTestLogger{})

	result, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.NotNil(t, result.Items[0].Plan, "plan must be populated from active trial referral when there is no subscription")
	assert.Equal(t, "pro", *result.Items[0].Plan)
	require.NotNil(t, result.Items[0].SubscriptionStatus)
	assert.Equal(t, "trialing", *result.Items[0].SubscriptionStatus)
	require.NotNil(t, result.Items[0].CurrentPeriodEnd)
	assert.Equal(t, trialEndsAt, *result.Items[0].CurrentPeriodEnd)
}

// Bug 3: When the trainer has both an active Stripe subscription AND an
// active referral, the Stripe subscription wins (we do not overwrite a paid
// plan with the trial display).
func TestAdminTrainerService_GetTrainersPaginated_SubscriptionOverridesTrialReferral(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	trainers := []entities.Trainer{newAdminTestTrainer(trainerID, "Paid", "Tester", account)}

	sub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: trainerID,
		Plan:   "pro",
		Status: entities.SubscriptionStatusActive,
	}
	referral := &entities.TrainerReferral{
		ID:                uuid.New(),
		ReferredTrainerID: trainerID,
		Status:            entities.TrainerReferralStatusTrial,
		TrialEndsAt:       time.Now().UTC().Add(15 * 24 * time.Hour),
	}

	trainerRepo := &adminTrainerRepoStub{trainers: trainers, total: 1}
	subRepo := &adminSubscriptionRepoStub{subs: []*entities.Subscription{sub}}
	referralRepo := &adminReferralRepoStub{
		activeTrials: map[uuid.UUID]*entities.TrainerReferral{trainerID: referral},
	}
	svc := newAdminTestServiceWithReferral(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, subRepo, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, referralRepo, nil, &adminTrainerTestLogger{})

	result, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	require.NotNil(t, result.Items[0].Plan)
	assert.Equal(t, "pro", *result.Items[0].Plan)
	require.NotNil(t, result.Items[0].SubscriptionStatus)
	// The subscription status (not "trialing") must be preserved.
	assert.Equal(t, "active", *result.Items[0].SubscriptionStatus)
}

func TestAdminTrainerService_GetTrainersPaginated_ContinuesOnSubscriptionPaymentError(t *testing.T) {
	t.Run("logs error but still returns trainers when subscription/payment fetch fails", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()
		accountID := uuid.New()
		account := newAdminTestAccount(accountID, false)
		trainers := []entities.Trainer{newAdminTestTrainer(trainerID, "Jane", "Smith", account)}

		logger := &adminTrainerTestLogger{}
		trainerRepo := &adminTrainerRepoStub{
			trainers: trainers,
			total:    1,
		}
		subRepo := &adminSubscriptionRepoStub{subsErr: errors.New("subscription fetch failed")}
		payRepo := &adminPaymentRepoStub{err: errors.New("payment fetch failed")}
		svc := newAdminTestService(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, subRepo, payRepo, &adminDeletionRepoStub{}, nil, logger)

		result, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

		require.NoError(t, err)
		assert.Len(t, result.Items, 1)
		assert.Equal(t, trainerID, result.Items[0].Id)
		// Subscription and payment data should be nil/empty since fetches failed
		assert.Nil(t, result.Items[0].Plan)
		assert.Nil(t, result.Items[0].SubscriptionStatus)
		assert.Nil(t, result.Items[0].LastPaymentAt)
		// Logger should have logged the error
		assert.True(t, logger.errorLogged)
	})
}

// --- UpdateTrainerFreeAccess Tests ---

func TestAdminTrainerService_UpdateTrainerFreeAccess_GrantFreeAccess(t *testing.T) {
	t.Run("grants free access successfully", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()
		accountID := uuid.New()
		account := newAdminTestAccount(accountID, false)

		accountRepo := &adminAccountRepoStub{}
		adminActionRepo := &adminActionRepoStub{}
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: account},
		}
		svc := newAdminTestService(trainerRepo, accountRepo, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		cmd := commands.UpdateTrainerFreeAccessCommand{
			TrainerID:     trainerID,
			HasFreeAccess: true,
			AdminEmail:    "admin@example.com",
		}
		err := svc.UpdateTrainerFreeAccess(ctx, cmd)

		require.NoError(t, err)
		// Account should have been updated with free access
		require.NotNil(t, accountRepo.updatedAccount)
		assert.True(t, accountRepo.updatedAccount.HasFreeAccess)
		assert.False(t, accountRepo.updatedAccount.UpdatedAt.IsZero())

		// Admin action should have been logged
		require.NotNil(t, adminActionRepo.lastAction)
		assert.Equal(t, "admin@example.com", adminActionRepo.lastAction.AdminEmail)
		assert.Equal(t, "update_trainer_free_access", adminActionRepo.lastAction.ActionType)
		assert.Equal(t, trainerID, adminActionRepo.lastAction.TargetId)
		assert.Equal(t, "trainer", adminActionRepo.lastAction.TargetType)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"old":false`)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"new":true`)
	})
}

func TestAdminTrainerService_UpdateTrainerFreeAccess_RevokeFreeAccess(t *testing.T) {
	t.Run("revokes free access successfully", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()
		accountID := uuid.New()
		account := newAdminTestAccount(accountID, true)

		accountRepo := &adminAccountRepoStub{}
		adminActionRepo := &adminActionRepoStub{}
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: account},
		}
		svc := newAdminTestService(trainerRepo, accountRepo, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		cmd := commands.UpdateTrainerFreeAccessCommand{
			TrainerID:     trainerID,
			HasFreeAccess: false,
			AdminEmail:    "admin@example.com",
		}
		err := svc.UpdateTrainerFreeAccess(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, accountRepo.updatedAccount)
		assert.False(t, accountRepo.updatedAccount.HasFreeAccess)

		require.NotNil(t, adminActionRepo.lastAction)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"old":true`)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"new":false`)
	})
}

func TestAdminTrainerService_UpdateTrainerFreeAccess_TrainerNotFound(t *testing.T) {
	t.Run("returns not found error when trainer does not exist", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		trainerRepo := &adminTrainerRepoStub{getErr: errors.New("trainer not found")}
		accountRepo := &adminAccountRepoStub{}
		svc := newAdminTestService(trainerRepo, accountRepo, &adminActionRepoStub{}, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		cmd := commands.UpdateTrainerFreeAccessCommand{
			TrainerID:     trainerID,
			HasFreeAccess: true,
			AdminEmail:    "admin@example.com",
		}
		err := svc.UpdateTrainerFreeAccess(ctx, cmd)

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, 404, appErr.HTTPStatus)
		assert.Equal(t, apperrors.ErrTrainerNotFound, appErr.Code)
		// Account should not have been updated
		assert.Nil(t, accountRepo.updatedAccount)
	})
}

func TestAdminTrainerService_UpdateTrainerFreeAccess_NilAccount(t *testing.T) {
	t.Run("returns not found error when trainer has nil account", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: nil},
		}
		accountRepo := &adminAccountRepoStub{}
		svc := newAdminTestService(trainerRepo, accountRepo, &adminActionRepoStub{}, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		cmd := commands.UpdateTrainerFreeAccessCommand{
			TrainerID:     trainerID,
			HasFreeAccess: true,
			AdminEmail:    "admin@example.com",
		}
		err := svc.UpdateTrainerFreeAccess(ctx, cmd)

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, 404, appErr.HTTPStatus)
		assert.Equal(t, apperrors.ErrAccountNotFound, appErr.Code)
		assert.Nil(t, accountRepo.updatedAccount)
	})
}

func TestAdminTrainerService_UpdateTrainerFreeAccess_AccountUpdateError(t *testing.T) {
	t.Run("returns error when account update fails", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()
		accountID := uuid.New()
		account := newAdminTestAccount(accountID, false)
		expectedErr := errors.New("database update failed")

		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: account},
		}
		accountRepo := &adminAccountRepoStub{updateErr: expectedErr}
		adminActionRepo := &adminActionRepoStub{}
		svc := newAdminTestService(trainerRepo, accountRepo, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		cmd := commands.UpdateTrainerFreeAccessCommand{
			TrainerID:     trainerID,
			HasFreeAccess: true,
			AdminEmail:    "admin@example.com",
		}
		err := svc.UpdateTrainerFreeAccess(ctx, cmd)

		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
		// Admin action should NOT have been logged since error occurred before that step
		assert.Nil(t, adminActionRepo.lastAction)
	})
}

func TestAdminTrainerService_UpdateTrainerFreeAccess_AdminActionCreateError(t *testing.T) {
	t.Run("logs error but does not return error when admin action create fails", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()
		accountID := uuid.New()
		account := newAdminTestAccount(accountID, false)

		logger := &adminTrainerTestLogger{}
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: account},
		}
		accountRepo := &adminAccountRepoStub{}
		adminActionRepo := &adminActionRepoStub{err: errors.New("admin action insert failed")}
		svc := newAdminTestService(trainerRepo, accountRepo, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, logger)

		cmd := commands.UpdateTrainerFreeAccessCommand{
			TrainerID:     trainerID,
			HasFreeAccess: true,
			AdminEmail:    "admin@example.com",
		}
		err := svc.UpdateTrainerFreeAccess(ctx, cmd)

		// Should NOT return error - admin action failure is non-critical
		require.NoError(t, err)
		// But the logger should have recorded the error
		assert.True(t, logger.errorLogged)
		// Account was still updated
		require.NotNil(t, accountRepo.updatedAccount)
		assert.True(t, accountRepo.updatedAccount.HasFreeAccess)
	})
}

func TestAdminTrainerService_UpdateTrainerInternal_Success(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	adminActionRepo := &adminActionRepoStub{}
	notificationSvc := &adminNotificationSvcStub{}
	trainerRepo := &adminTrainerRepoStub{
		trainerByID: &entities.Trainer{Id: trainerID, FirstName: "Test", LastName: "Trainer", Account: account},
	}
	svc := newAdminTestService(
		trainerRepo,
		&adminAccountRepoStub{},
		adminActionRepo,
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		notificationSvc,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateTrainerInternal(ctx, commands.UpdateTrainerInternalCommand{
		TrainerID:  trainerID,
		IsInternal: true,
		AdminEmail: "admin@example.com",
	})

	require.NoError(t, err)
	require.NotNil(t, trainerRepo.updatedTrainer)
	assert.True(t, trainerRepo.updatedTrainer.IsInternal)
	assert.False(t, trainerRepo.updatedTrainer.UpdatedAt.IsZero())
	require.NotNil(t, adminActionRepo.lastAction)
	assert.Equal(t, "update_trainer_internal_visibility", adminActionRepo.lastAction.ActionType)
	assert.Contains(t, adminActionRepo.lastAction.Metadata, `"old":false`)
	assert.Contains(t, adminActionRepo.lastAction.Metadata, `"new":true`)
	assert.Equal(t, uuid.UUIDs{accountID}, notificationSvc.silentSyncIDs)
	assert.Equal(t, []string{SyncTrainers}, notificationSvc.silentSyncTargets)
}

func TestAdminTrainerService_UpdateTrainerInternal_NotifiesActiveAccounts(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	changedTrainerAccountID := uuid.New()
	activeAccountIDs := uuid.UUIDs{uuid.New(), uuid.New(), changedTrainerAccountID}
	notificationSvc := &adminNotificationSvcStub{}
	accountRepo := &adminAccountRepoStub{activeAccountIDs: activeAccountIDs}
	trainerRepo := &adminTrainerRepoStub{
		trainerByID: &entities.Trainer{Id: trainerID, Account: newAdminTestAccount(changedTrainerAccountID, false)},
	}
	svc := newAdminTestService(
		trainerRepo,
		accountRepo,
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		notificationSvc,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateTrainerInternal(ctx, commands.UpdateTrainerInternalCommand{
		TrainerID:  trainerID,
		IsInternal: true,
		AdminEmail: "admin@example.com",
	})

	require.NoError(t, err)
	assert.True(t, accountRepo.getActiveAccountIDsCalled)
	assert.Equal(t, activeAccountIDs, notificationSvc.silentSyncIDs)
	assert.Equal(t, []string{SyncTrainers}, notificationSvc.silentSyncTargets)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_Success(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	adminActionRepo := &adminActionRepoStub{}
	notificationSvc := &adminNotificationSvcStub{}
	trainerRepo := &adminTrainerRepoStub{}
	accountRepo := &adminAccountRepoStub{accountByID: account}
	svc := newAdminTestService(
		trainerRepo,
		accountRepo,
		adminActionRepo,
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		notificationSvc,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountID:               accountID,
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.NoError(t, err)
	require.NotNil(t, accountRepo.updatedAccount)
	assert.True(t, accountRepo.updatedAccount.CanViewInternalTrainers)
	assert.True(t, trainerRepo.touchInternalTrainersCalled)
	assert.False(t, trainerRepo.touchInternalTrainersAt.IsZero())
	require.NotNil(t, adminActionRepo.lastAction)
	assert.Equal(t, "update_internal_trainer_access", adminActionRepo.lastAction.ActionType)
	assert.Equal(t, accountID, adminActionRepo.lastAction.TargetId)
	assert.Equal(t, "account", adminActionRepo.lastAction.TargetType)
	assert.Contains(t, adminActionRepo.lastAction.Metadata, `"old":false`)
	assert.Contains(t, adminActionRepo.lastAction.Metadata, `"new":true`)
	assert.Equal(t, uuid.UUIDs{accountID}, notificationSvc.silentSyncIDs)
	assert.Equal(t, []string{SyncTrainers}, notificationSvc.silentSyncTargets)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_ByEmail(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	adminActionRepo := &adminActionRepoStub{}
	trainerRepo := &adminTrainerRepoStub{}
	accountRepo := &adminAccountRepoStub{accountByEmail: account}
	svc := newAdminTestService(
		trainerRepo,
		accountRepo,
		adminActionRepo,
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountEmail:            "trainer@example.com",
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.NoError(t, err)
	require.NotNil(t, accountRepo.updatedAccount)
	assert.Equal(t, accountID, accountRepo.updatedAccount.Id)
	assert.True(t, accountRepo.updatedAccount.CanViewInternalTrainers)
	assert.True(t, trainerRepo.touchInternalTrainersCalled)
	require.NotNil(t, adminActionRepo.lastAction)
	assert.Equal(t, accountID, adminActionRepo.lastAction.TargetId)
}

func TestAdminTrainerService_UpdateTrainerInternal_TrainerNotFound(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()

	trainerRepo := &adminTrainerRepoStub{getErr: errors.New("trainer not found")}
	svc := newAdminTestService(
		trainerRepo,
		&adminAccountRepoStub{},
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateTrainerInternal(ctx, commands.UpdateTrainerInternalCommand{
		TrainerID:  trainerID,
		IsInternal: true,
		AdminEmail: "admin@example.com",
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrTrainerNotFound, appErr.Code)
}

func TestAdminTrainerService_UpdateTrainerInternal_RepoUpdateError(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	accountID := uuid.New()
	expectedErr := errors.New("database update failed")

	trainerRepo := &adminTrainerRepoStub{
		trainerByID: &entities.Trainer{Id: trainerID, Account: newAdminTestAccount(accountID, false)},
		updateErr:   expectedErr,
	}
	svc := newAdminTestService(
		trainerRepo,
		&adminAccountRepoStub{},
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateTrainerInternal(ctx, commands.UpdateTrainerInternalCommand{
		TrainerID:  trainerID,
		IsInternal: true,
		AdminEmail: "admin@example.com",
	})

	require.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestAdminTrainerService_UpdateTrainerInternal_NilNotificationSvc(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	accountID := uuid.New()

	trainerRepo := &adminTrainerRepoStub{
		trainerByID: &entities.Trainer{Id: trainerID, Account: newAdminTestAccount(accountID, false)},
	}
	svc := newAdminTestService(
		trainerRepo,
		&adminAccountRepoStub{},
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateTrainerInternal(ctx, commands.UpdateTrainerInternalCommand{
		TrainerID:  trainerID,
		IsInternal: true,
		AdminEmail: "admin@example.com",
	})

	require.NoError(t, err)
	require.NotNil(t, trainerRepo.updatedTrainer)
	assert.True(t, trainerRepo.updatedTrainer.IsInternal)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_AccountNotFound(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()

	accountRepo := &adminAccountRepoStub{getByIDErr: errors.New("account not found")}
	svc := newAdminTestService(
		&adminTrainerRepoStub{},
		accountRepo,
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountID:               accountID,
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrAccountNotFound, appErr.Code)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_AccountByEmailNotFound(t *testing.T) {
	ctx := context.Background()

	accountRepo := &adminAccountRepoStub{getByEmailErr: errors.New("account not found")}
	svc := newAdminTestService(
		&adminTrainerRepoStub{},
		accountRepo,
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountEmail:            "nonexistent@example.com",
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrAccountNotFound, appErr.Code)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_RepoUpdateError(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	expectedErr := errors.New("database update failed")

	accountRepo := &adminAccountRepoStub{
		accountByID: account,
		updateErr:   expectedErr,
	}
	svc := newAdminTestService(
		&adminTrainerRepoStub{},
		accountRepo,
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountID:               accountID,
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_TouchInternalTrainersError(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)
	expectedErr := errors.New("touch internal trainers failed")

	trainerRepo := &adminTrainerRepoStub{touchInternalTrainersErr: expectedErr}
	accountRepo := &adminAccountRepoStub{accountByID: account}
	adminActionRepo := &adminActionRepoStub{}
	svc := newAdminTestService(
		trainerRepo,
		accountRepo,
		adminActionRepo,
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		&adminNotificationSvcStub{},
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountID:               accountID,
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.Error(t, err)
	assert.Equal(t, expectedErr, err)
	assert.True(t, trainerRepo.touchInternalTrainersCalled)
	assert.Nil(t, accountRepo.updatedAccount)
	assert.Nil(t, adminActionRepo.lastAction)
}

func TestAdminTrainerService_UpdateAccountInternalTrainerAccess_NilNotificationSvc(t *testing.T) {
	ctx := context.Background()
	accountID := uuid.New()
	account := newAdminTestAccount(accountID, false)

	accountRepo := &adminAccountRepoStub{accountByID: account}
	svc := newAdminTestService(
		&adminTrainerRepoStub{},
		accountRepo,
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	err := svc.UpdateAccountInternalTrainerAccess(ctx, commands.UpdateAccountInternalTrainerAccessCommand{
		AccountID:               accountID,
		CanViewInternalTrainers: true,
		AdminEmail:              "admin@example.com",
	})

	require.NoError(t, err)
	require.NotNil(t, accountRepo.updatedAccount)
	assert.True(t, accountRepo.updatedAccount.CanViewInternalTrainers)
}

// --- GetStats Tests ---

func TestAdminTrainerService_GetStats_Success(t *testing.T) {
	t.Run("returns aggregated stats from all repositories", func(t *testing.T) {
		ctx := context.Background()

		trainerRepo := &adminTrainerRepoStub{
			countTotal: 50,
			countSince: 5,
		}
		accountRepo := &adminAccountRepoStub{
			freeAccessCount:          10,
			pendingVerificationCount: 3,
			verifiedSinceCount:       8,
		}
		subRepo := &adminSubscriptionRepoStub{
			stats: repositories.SubscriptionStats{
				ActiveCount:       30,
				TrialingCount:     7,
				ProCount:          15,
				ExpiringSoonCount: 4,
			},
		}
		deletionRepo := &adminDeletionRepoStub{
			countByStatus: map[string]int64{
				entities.DeletionStatusFailed:  2,
				entities.DeletionStatusPartial: 1,
			},
			staleInProgress: 1,
		}
		svc := newAdminTestService(trainerRepo, accountRepo, &adminActionRepoStub{}, subRepo, &adminPaymentRepoStub{}, deletionRepo, nil, &adminTrainerTestLogger{})

		stats, err := svc.GetStats(ctx)

		require.NoError(t, err)
		assert.Equal(t, int64(50), stats.TotalTrainers)
		assert.Equal(t, int64(10), stats.FreeAccessCount)
		assert.Equal(t, int64(30), stats.ActiveSubscriptionsCount)
		assert.Equal(t, int64(7), stats.TrialingCount)
		assert.Equal(t, int64(15), stats.ProPlanCount)
		assert.Equal(t, int64(4), stats.ExpiringSoonCount)
		assert.Equal(t, int64(5), stats.NewTrainersThisMonth)
		assert.Equal(t, int64(3), stats.PendingVerificationCount)
		assert.Equal(t, int64(8), stats.VerifiedThisMonthCount)
		assert.Equal(t, int64(2), stats.FailedDeletionsCount)
		assert.Equal(t, int64(1), stats.PartialDeletionsCount)
		assert.Equal(t, int64(1), stats.StaleInProgressDeletions)
	})
}

func TestAdminTrainerService_GetStats_RepoError(t *testing.T) {
	t.Run("returns error when any repository fails", func(t *testing.T) {
		ctx := context.Background()
		expectedErr := errors.New("stats database error")

		logger := &adminTrainerTestLogger{}
		trainerRepo := &adminTrainerRepoStub{
			countTotalErr: expectedErr,
		}
		svc := newAdminTestService(trainerRepo, &adminAccountRepoStub{}, &adminActionRepoStub{}, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, logger)

		stats, err := svc.GetStats(ctx)

		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
		assert.True(t, logger.errorLogged)
		// Stats should be zero-valued on error
		assert.Equal(t, dtos.AdminStatsDto{}, stats)
	})
}

// --- GetActionsPaginated Tests ---

func TestAdminTrainerService_GetActionsPaginated_Success(t *testing.T) {
	t.Run("returns paginated admin actions", func(t *testing.T) {
		ctx := context.Background()
		now := time.Now().UTC()

		actions := []entities.AdminAction{
			{
				Id:         uuid.New(),
				AdminEmail: "admin@example.com",
				ActionType: "update_trainer_free_access",
				TargetId:   uuid.New(),
				TargetType: "trainer",
				Metadata:   `{"old":false,"new":true}`,
				CreatedAt:  now.Add(-1 * time.Hour),
			},
			{
				Id:         uuid.New(),
				AdminEmail: "admin@example.com",
				ActionType: "update_trainer_free_access",
				TargetId:   uuid.New(),
				TargetType: "trainer",
				Metadata:   `{"old":true,"new":false}`,
				CreatedAt:  now,
			},
		}

		adminActionRepo := &adminActionRepoStub{
			actions: actions,
			total:   2,
		}
		svc := newAdminTestService(&adminTrainerRepoStub{}, &adminAccountRepoStub{}, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		result, err := svc.GetActionsPaginated(ctx, 1, 10)

		require.NoError(t, err)
		assert.Equal(t, 1, result.Page)
		assert.Equal(t, 10, result.PageSize)
		assert.Equal(t, int64(2), result.TotalItems)
		assert.Equal(t, 1, result.TotalPages)
		require.Len(t, result.Items, 2)

		assert.Equal(t, "admin@example.com", result.Items[0].AdminEmail)
		assert.Equal(t, "update_trainer_free_access", result.Items[0].ActionType)
		assert.Equal(t, "trainer", result.Items[0].TargetType)
		assert.Equal(t, `{"old":false,"new":true}`, result.Items[0].Metadata)
		assert.Equal(t, "admin@example.com", result.Items[1].AdminEmail)
	})
}

func TestAdminTrainerService_GetActionsPaginated_EmptyResults(t *testing.T) {
	t.Run("returns empty response when no actions exist", func(t *testing.T) {
		ctx := context.Background()

		adminActionRepo := &adminActionRepoStub{
			actions: []entities.AdminAction{},
			total:   0,
		}
		svc := newAdminTestService(&adminTrainerRepoStub{}, &adminAccountRepoStub{}, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		result, err := svc.GetActionsPaginated(ctx, 1, 10)

		require.NoError(t, err)
		assert.Empty(t, result.Items)
		assert.Equal(t, int64(0), result.TotalItems)
		assert.Equal(t, 0, result.TotalPages)
	})
}

func TestAdminTrainerService_GetActionsPaginated_RepoError(t *testing.T) {
	t.Run("returns error when admin action repo fails", func(t *testing.T) {
		ctx := context.Background()
		expectedErr := errors.New("database query failed")

		adminActionRepo := &adminActionRepoStub{err: expectedErr}
		svc := newAdminTestService(&adminTrainerRepoStub{}, &adminAccountRepoStub{}, adminActionRepo, &adminSubscriptionRepoStub{}, &adminPaymentRepoStub{}, &adminDeletionRepoStub{}, nil, &adminTrainerTestLogger{})

		_, err := svc.GetActionsPaginated(ctx, 1, 10)

		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
	})
}

// newAdminTestServiceWithProfile builds an admin trainer service with an explicit
// profile repository so verified/featured behavior can be exercised directly.
func newAdminTestServiceWithProfile(
	trainerRepo *adminTrainerRepoStub,
	profileRepo *adminProfileRepoStub,
	adminActionRepo *adminActionRepoStub,
) interfaces.AdminTrainerService {
	return NewAdminTrainer(
		trainerRepo,
		profileRepo,
		&adminAccountRepoStub{},
		adminActionRepo,
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		&adminReferralRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)
}

func TestAdminTrainerService_UpdateTrainerVerified(t *testing.T) {
	t.Run("sets verified status and logs action", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		profileRepo := &adminProfileRepoStub{
			profile: &entities.TrainerProfile{TrainerId: trainerID, IsVerified: false},
		}
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: newAdminTestAccount(uuid.New(), false)},
		}
		adminActionRepo := &adminActionRepoStub{}
		svc := newAdminTestServiceWithProfile(trainerRepo, profileRepo, adminActionRepo)

		err := svc.UpdateTrainerVerified(ctx, commands.UpdateTrainerVerifiedCommand{
			TrainerID:  trainerID,
			IsVerified: true,
			AdminEmail: "admin@example.com",
		})

		require.NoError(t, err)
		require.NotNil(t, profileRepo.updated)
		assert.True(t, profileRepo.updated.IsVerified)
		assert.False(t, profileRepo.updated.UpdatedAt.IsZero())

		// The trainer row is touched so the change propagates through incremental sync.
		require.NotNil(t, trainerRepo.updatedTrainer)
		assert.Equal(t, trainerID, trainerRepo.updatedTrainer.Id)
		assert.False(t, trainerRepo.updatedTrainer.UpdatedAt.IsZero())

		require.NotNil(t, adminActionRepo.lastAction)
		assert.Equal(t, "update_trainer_verified", adminActionRepo.lastAction.ActionType)
		assert.Equal(t, trainerID, adminActionRepo.lastAction.TargetId)
		assert.Equal(t, "trainer", adminActionRepo.lastAction.TargetType)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"old":false`)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"new":true`)
	})

	t.Run("auto-creates an unpublished portfolio when none exists", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		profileRepo := &adminProfileRepoStub{
			getErr: apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "trainer_profile_not_found"),
		}
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, FirstName: "New", LastName: "Trainer", Account: newAdminTestAccount(uuid.New(), false)},
		}
		adminActionRepo := &adminActionRepoStub{}
		svc := newAdminTestServiceWithProfile(trainerRepo, profileRepo, adminActionRepo)

		err := svc.UpdateTrainerVerified(ctx, commands.UpdateTrainerVerifiedCommand{
			TrainerID:  trainerID,
			IsVerified: true,
			AdminEmail: "admin@example.com",
		})

		require.NoError(t, err)
		// A portfolio was created, and it stays unpublished.
		require.NotNil(t, profileRepo.created)
		assert.False(t, profileRepo.created.IsPublished)
		assert.Equal(t, trainerID, profileRepo.created.TrainerId)
		// The verified flag was then applied and persisted.
		require.NotNil(t, profileRepo.updated)
		assert.True(t, profileRepo.updated.IsVerified)
		require.NotNil(t, adminActionRepo.lastAction)
		assert.Equal(t, "update_trainer_verified", adminActionRepo.lastAction.ActionType)
	})

	t.Run("returns not found when trainer does not exist", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		profileRepo := &adminProfileRepoStub{}
		trainerRepo := &adminTrainerRepoStub{getErr: errors.New("trainer not found")}
		adminActionRepo := &adminActionRepoStub{}
		svc := newAdminTestServiceWithProfile(trainerRepo, profileRepo, adminActionRepo)

		err := svc.UpdateTrainerVerified(ctx, commands.UpdateTrainerVerifiedCommand{
			TrainerID:  trainerID,
			IsVerified: true,
			AdminEmail: "admin@example.com",
		})

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, 404, appErr.HTTPStatus)
		assert.Equal(t, apperrors.ErrTrainerNotFound, appErr.Code)
		assert.Nil(t, profileRepo.created)
		assert.Nil(t, profileRepo.updated)
		assert.Nil(t, adminActionRepo.lastAction)
	})

	t.Run("aborts without persisting the flag when the trainer touch fails", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		profileRepo := &adminProfileRepoStub{
			profile: &entities.TrainerProfile{TrainerId: trainerID, IsVerified: false},
		}
		// The trainer touch (trainerRepo.Update) fails. Because the touch runs before
		// the profile write, the verified flag must NOT be persisted — otherwise the
		// change would be orphaned from incremental sync (trainers.updated_at unmoved).
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: newAdminTestAccount(uuid.New(), false)},
			updateErr:   errors.New("db write failed"),
		}
		adminActionRepo := &adminActionRepoStub{}
		svc := newAdminTestServiceWithProfile(trainerRepo, profileRepo, adminActionRepo)

		err := svc.UpdateTrainerVerified(ctx, commands.UpdateTrainerVerifiedCommand{
			TrainerID:  trainerID,
			IsVerified: true,
			AdminEmail: "admin@example.com",
		})

		require.Error(t, err)
		assert.Nil(t, profileRepo.updated, "profile flag must not be persisted when the touch fails")
		assert.Nil(t, adminActionRepo.lastAction, "no audit entry when the change did not complete")
	})
}

func TestAdminTrainerService_UpdateTrainerFeatured(t *testing.T) {
	t.Run("sets featured status and logs action", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		profileRepo := &adminProfileRepoStub{
			profile: &entities.TrainerProfile{TrainerId: trainerID, IsFeatured: true},
		}
		trainerRepo := &adminTrainerRepoStub{
			trainerByID: &entities.Trainer{Id: trainerID, Account: newAdminTestAccount(uuid.New(), false)},
		}
		adminActionRepo := &adminActionRepoStub{}
		svc := newAdminTestServiceWithProfile(trainerRepo, profileRepo, adminActionRepo)

		err := svc.UpdateTrainerFeatured(ctx, commands.UpdateTrainerFeaturedCommand{
			TrainerID:  trainerID,
			IsFeatured: false,
			AdminEmail: "admin@example.com",
		})

		require.NoError(t, err)
		require.NotNil(t, profileRepo.updated)
		assert.False(t, profileRepo.updated.IsFeatured)

		// The trainer row is touched so the change propagates through incremental sync.
		require.NotNil(t, trainerRepo.updatedTrainer)
		assert.Equal(t, trainerID, trainerRepo.updatedTrainer.Id)
		assert.False(t, trainerRepo.updatedTrainer.UpdatedAt.IsZero())

		require.NotNil(t, adminActionRepo.lastAction)
		assert.Equal(t, "update_trainer_featured", adminActionRepo.lastAction.ActionType)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"old":true`)
		assert.Contains(t, adminActionRepo.lastAction.Metadata, `"new":false`)
	})
}

func TestAdminTrainerService_GetTrainersPaginated_EnrichesVerifiedFeatured(t *testing.T) {
	ctx := context.Background()
	trainerID := uuid.New()
	account := newAdminTestAccount(uuid.New(), false)
	trainers := []entities.Trainer{newAdminTestTrainer(trainerID, "Verified", "Tester", account)}

	trainerRepo := &adminTrainerRepoStub{trainers: trainers, total: 1}
	profileRepo := &adminProfileRepoStub{
		byTrainerIds: map[uuid.UUID]*entities.TrainerProfile{
			trainerID: {TrainerId: trainerID, IsVerified: true, IsFeatured: true},
		},
	}
	svc := NewAdminTrainer(
		trainerRepo,
		profileRepo,
		&adminAccountRepoStub{},
		&adminActionRepoStub{},
		&adminSubscriptionRepoStub{},
		&adminPaymentRepoStub{},
		&adminDeletionRepoStub{},
		&adminReferralRepoStub{},
		nil,
		&adminTrainerTestLogger{},
	)

	result, err := svc.GetTrainersPaginated(ctx, 1, 10, "", "", "", "")

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	assert.True(t, result.Items[0].IsVerified)
	assert.True(t, result.Items[0].IsFeatured)
}

func (s *adminNotificationSvcStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *adminNotificationSvcStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
