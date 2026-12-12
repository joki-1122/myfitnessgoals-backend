package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/cache"
)

// Stub implementations for testing

type stubCurrentUserService struct {
	user    *shared.CurrentUser
	trainer *entities.Trainer
	err     error
}

func (s *stubCurrentUserService) Get(_ context.Context) (*shared.CurrentUser, error) {
	return s.user, s.err
}

func (s *stubCurrentUserService) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return s.trainer, s.err
}

func (s *stubCurrentUserService) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type stubSubscriptionGateway struct {
	checkoutURL            string
	err                    error
	trialCheckoutCalled    bool
	trialCheckoutTrialDays int64
	standardCheckoutCalled bool
	trialCheckoutPlan      string
}

func (s *stubSubscriptionGateway) CreateCheckoutSession(_ context.Context, _, _, _ string) (string, error) {
	s.standardCheckoutCalled = true
	return s.checkoutURL, s.err
}

func (s *stubSubscriptionGateway) CreateTrialCheckoutSession(_ context.Context, _, _, plan string, trialDays int64) (string, error) {
	s.trialCheckoutCalled = true
	s.trialCheckoutPlan = plan
	s.trialCheckoutTrialDays = trialDays
	return s.checkoutURL, s.err
}

func (s *stubSubscriptionGateway) ListPlans(_ context.Context) ([]gateway.PlanModel, error) {
	return nil, nil
}

func (s *stubSubscriptionGateway) CancelSubscription(_ context.Context, _ string) error {
	return nil
}

type stubCustomerGateway struct {
	customerID string
	err        error
}

func (s *stubCustomerGateway) Create(_ context.Context, _, _, _, _ string) (string, error) {
	return s.customerID, s.err
}

type stubWebhookGateway struct{}

func (s *stubWebhookGateway) ProcessEvent(_ context.Context, _ []byte, _ string) (*gateway.WebhookResult, error) {
	return nil, nil
}

type stubPaymentRepository struct{}

func (s *stubPaymentRepository) Create(_ context.Context, _ *entities.Payment) error {
	return nil
}

func (s *stubPaymentRepository) Upsert(_ context.Context, _ *entities.Payment) error {
	return nil
}

func (s *stubPaymentRepository) GetByID(_ context.Context, _ uuid.UUID) (*entities.Payment, error) {
	return nil, nil
}

func (s *stubPaymentRepository) GetByStripePaymentID(_ context.Context, _ string) (*entities.Payment, error) {
	return nil, nil
}

func (s *stubPaymentRepository) GetByUserID(_ context.Context, _ string) ([]*entities.Payment, error) {
	return nil, nil
}

func (s *stubPaymentRepository) GetByTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int, _ []string, _, _ *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	return nil, 0, nil
}

func (s *stubPaymentRepository) Update(_ context.Context, _ *entities.Payment) error {
	return nil
}

func (s *stubPaymentRepository) ListByStatus(_ context.Context, _ entities.PaymentStatus) ([]*entities.Payment, error) {
	return nil, nil
}

func (s *stubPaymentRepository) GetQueuePaginated(_ context.Context, _, _ int, _ []string, _ string, _, _ *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	return nil, 0, nil
}

func (s *stubPaymentRepository) GetQueueItemByID(_ context.Context, _ uuid.UUID) (*repositories.PaymentQueueItem, error) {
	return nil, nil
}
func (s *stubPaymentRepository) GetLastSucceededByUserIDs(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]time.Time, error) {
	return nil, nil
}

type stubWebhookEventRepository struct{}

func (s *stubWebhookEventRepository) TryClaim(_ context.Context, _ *entities.WebhookEvent) error {
	return nil
}

func (s *stubWebhookEventRepository) GetPaginated(_ context.Context, _, _ int, _, _ *time.Time, _ string) ([]entities.WebhookEvent, int64, error) {
	return nil, 0, nil
}

func (s *stubWebhookEventRepository) GetEventTypeCounts(_ context.Context, _, _ *time.Time) ([]repositories.WebhookEventTypeCount, error) {
	return nil, nil
}

type stubCacheClient struct{}

func (s *stubCacheClient) Get(_ context.Context, _ string) (string, error) {
	return "", nil
}

func (s *stubCacheClient) Set(_ context.Context, _ string, _ any, _ time.Duration) error {
	return nil
}

func (s *stubCacheClient) Remove(_ context.Context, _ string) error {
	return nil
}

type subscriptionContractRepositoryStub struct {
	stubContractRepository
	activeCount      int
	countErr         error
	countActiveCalls int
}

func (r *subscriptionContractRepositoryStub) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	r.countActiveCalls++
	return r.activeCount, r.countErr
}

type stubNotificationService struct{}

func (s *stubNotificationService) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}

func (s *stubNotificationService) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (s *stubNotificationService) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (s *stubNotificationService) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (s *stubNotificationService) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (s *stubNotificationService) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

// Test-specific subscription repository that can be configured per test
type testSubscriptionRepository struct {
	latestActive         *entities.Subscription
	err                  error
	getLatestActiveCalls int
}

func (r *testSubscriptionRepository) Create(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (r *testSubscriptionRepository) Upsert(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (r *testSubscriptionRepository) GetByID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) GetByStripeSubscriptionID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) GetByUserID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) GetLatestActiveByUserID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	r.getLatestActiveCalls++
	return r.latestActive, r.err
}

func (r *testSubscriptionRepository) Update(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (r *testSubscriptionRepository) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *testSubscriptionRepository) ListByStatus(_ context.Context, _ entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) ListActiveSubscriptions(_ context.Context) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) GetActiveByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) GetLatestByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) GetSubscriptionStats(_ context.Context) (repositories.SubscriptionStats, error) {
	return repositories.SubscriptionStats{}, nil
}

func (r *testSubscriptionRepository) ListSubscriptionsForReminder(_ context.Context, _ int) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *testSubscriptionRepository) MarkReminderSent(_ context.Context, _ uuid.UUID) error {
	return nil
}

// Test-specific account repository for subscription tests
type testAccountRepository struct {
	account *entities.Account
	err     error
}

func (r *testAccountRepository) Create(_ context.Context, _ *entities.Account) error {
	return nil
}

func (r *testAccountRepository) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return nil, nil
}

func (r *testAccountRepository) Update(_ context.Context, _ *entities.Account) error {
	return nil
}

func (r *testAccountRepository) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (r *testAccountRepository) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return r.account, r.err
}

func (r *testAccountRepository) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (r *testAccountRepository) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (r *testAccountRepository) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (r *testAccountRepository) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *testAccountRepository) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (r *testAccountRepository) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return r.account, r.err
}

func (r *testAccountRepository) Transaction(_ context.Context, fn func(context.Context, repositories.AccountRepository) error) error {
	return fn(context.Background(), r)
}

func (r *testAccountRepository) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (r *testAccountRepository) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (r *testAccountRepository) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (r *testAccountRepository) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (r *testAccountRepository) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *testAccountRepository) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *testAccountRepository) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type testReferralRepository struct {
	activeTrial         *entities.TrainerReferral
	latestUnconverted   *entities.TrainerReferral
	markConvertedCalled bool
	markExpiredCalled   bool
	err                 error
}

func (r *testReferralRepository) Create(_ context.Context, _ *entities.TrainerReferral) error {
	return nil
}

func (r *testReferralRepository) GetActiveTrialByTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (*entities.TrainerReferral, error) {
	return r.activeTrial, r.err
}

func (r *testReferralRepository) GetActiveTrialsByReferredTrainerIDs(_ context.Context, _ []uuid.UUID, _ time.Time) (map[uuid.UUID]*entities.TrainerReferral, error) {
	return nil, nil
}

func (r *testReferralRepository) GetLatestUnconvertedByReferredTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerReferral, error) {
	return r.latestUnconverted, nil
}

func (r *testReferralRepository) MarkConverted(_ context.Context, _ uuid.UUID, _ string, _ time.Time) error {
	r.markConvertedCalled = true
	return nil
}

func (r *testReferralRepository) MarkExpired(_ context.Context, _ uuid.UUID, _ time.Time) error {
	r.markExpiredCalled = true
	return nil
}

func (r *testReferralRepository) ExpireOverdueByAffiliateTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	return 0, nil
}

func (r *testReferralRepository) GetByAffiliateTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int) ([]repositories.ReferralHistoryItem, int64, error) {
	return nil, 0, nil
}

func (r *testReferralRepository) GetSummaryByAffiliateTrainerID(_ context.Context, _ uuid.UUID) (repositories.ReferralSummary, error) {
	return repositories.ReferralSummary{}, nil
}

var _ repositories.AccountRepository = (*testAccountRepository)(nil)
var _ repositories.SubscriptionRepository = (*testSubscriptionRepository)(nil)
var _ gateway.SubscriptionGateway = (*stubSubscriptionGateway)(nil)
var _ cache.Client = (*stubCacheClient)(nil)
var _ interfaces.NotificationService = (*stubNotificationService)(nil)

// Tests

func TestSubscriptionService_Create_DuplicatePlan_ReturnsConflict(t *testing.T) {
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	// Setup account with stripe customer ID
	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	// Setup existing active subscription with the same plan
	existingSub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: userID,
		Plan:   "pro_monthly",
		Status: entities.SubscriptionStatusActive,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: existingSub},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly", // Same plan as existing subscription
	}

	_, err := svc.Create(context.Background(), cmd)

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, assert.ErrorAs(t, err, &appErr))
	assert.Equal(t, apperrors.ConflictError, appErr.Type)
	assert.Equal(t, apperrors.ErrSubscriptionPlanAlreadyActive, appErr.Code)
	assert.Equal(t, 409, appErr.HTTPStatus)
}

func TestSubscriptionService_Create_DifferentPlan_Succeeds(t *testing.T) {
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	// Setup account with stripe customer ID
	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	// Setup existing active subscription with a DIFFERENT plan
	existingSub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: userID,
		Plan:   "basic_monthly", // Different plan
		Status: entities.SubscriptionStatusActive,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: existingSub},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly", // Different plan than existing
	}

	url, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/test", *url)
}

func TestSubscriptionService_Create_NoExistingSubscription_Succeeds(t *testing.T) {
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	// Setup account with stripe customer ID
	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil}, // No existing subscription
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly",
	}

	url, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/test", *url)
}

func TestSubscriptionService_Create_ActiveReferralProPlan_UsesStripeTrialCheckout(t *testing.T) {
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()
	trialEndsAt := time.Now().UTC().Add(36 * time.Hour)

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	referral := entities.NewTrainerReferral(uuid.New(), userID, "AFF12345", time.Now().UTC())
	referral.TrialEndsAt = trialEndsAt

	subGateway := &stubSubscriptionGateway{
		checkoutURL: "https://checkout.stripe.com/trial",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user: &shared.CurrentUser{
				Id:   userID,
				Type: entities.TrainerAccount,
			},
			trainer: &entities.Trainer{
				Id:        trainerID,
				FirstName: "Test",
				LastName:  "Trainer",
			},
		},
		subGateway:       subGateway,
		custGateway:      &stubCustomerGateway{customerID: stripeCustomerID},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		referralRepo:     &testReferralRepository{activeTrial: referral},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	url, err := svc.Create(context.Background(), &commands.CreateSubscriptionCommand{Plan: "pro"})

	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/trial", *url)
	assert.True(t, subGateway.trialCheckoutCalled)
	assert.False(t, subGateway.standardCheckoutCalled)
	assert.Equal(t, "pro", subGateway.trialCheckoutPlan)
	assert.EqualValues(t, 2, subGateway.trialCheckoutTrialDays)
}

func TestRemainingTrialDays_CeilsAndCapsAtThirtyDays(t *testing.T) {
	now := time.Date(2026, 4, 28, 10, 0, 0, 0, time.UTC)

	assert.EqualValues(t, 0, remainingTrialDays(now, now))
	assert.EqualValues(t, 1, remainingTrialDays(now.Add(time.Hour), now))
	assert.EqualValues(t, 2, remainingTrialDays(now.Add(25*time.Hour), now))
	assert.EqualValues(t, 30, remainingTrialDays(now.Add(45*24*time.Hour), now))
}

// Edge case tests

func TestSubscriptionService_Create_CancelAtPeriodEnd_Succeeds(t *testing.T) {
	// User should be able to resubscribe to "undo" a pending cancellation
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	// Existing subscription with cancel_at_period_end = true
	cancelAtEnd := true
	existingSub := &entities.Subscription{
		ID:                uuid.New(),
		UserID:            userID,
		Plan:              "pro_monthly",
		Status:            entities.SubscriptionStatusActive,
		CancelAtPeriodEnd: cancelAtEnd,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: existingSub},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly", // Same plan, but cancel_at_period_end is true
	}

	url, err := svc.Create(context.Background(), cmd)

	// Should succeed - user is "coming back"
	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/test", *url)
}

func TestSubscriptionService_Create_TrialingSamePlan_ReturnsConflict(t *testing.T) {
	// Trialing is treated as "active" - should block duplicate plan
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	// Existing subscription in trialing status
	existingSub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: userID,
		Plan:   "pro_monthly",
		Status: entities.SubscriptionStatusTrialing,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: existingSub},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly", // Same plan while trialing
	}

	_, err := svc.Create(context.Background(), cmd)

	// Should fail - trialing is treated as active
	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, assert.ErrorAs(t, err, &appErr))
	assert.Equal(t, apperrors.ErrSubscriptionPlanAlreadyActive, appErr.Code)
}

func TestSubscriptionService_Create_TrialingDifferentPlan_Succeeds(t *testing.T) {
	// User can upgrade from trialing "basic" to paid "pro"
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	// Existing subscription in trialing status with different plan
	existingSub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: userID,
		Plan:   "basic_monthly",
		Status: entities.SubscriptionStatusTrialing,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: existingSub},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly", // Different plan - upgrade from basic
	}

	url, err := svc.Create(context.Background(), cmd)

	// Should succeed - early upgrade from trial
	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/test", *url)
}

func TestSubscriptionService_Create_PastDueSamePlan_Succeeds(t *testing.T) {
	// Past due is NOT "active" per IsActive() - allow fresh payment attempt
	userID := uuid.New()
	stripeCustomerID := "cus_test123"
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &stripeCustomerID,
		IsEmailConfirmed: true,
	}

	// Existing subscription in past_due status
	existingSub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: userID,
		Plan:   "pro_monthly",
		Status: entities.SubscriptionStatusPastDue,
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: existingSub},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly", // Same plan, but past_due is not "active"
	}

	url, err := svc.Create(context.Background(), cmd)

	// Should succeed - past_due is not considered active, allow fresh payment
	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/test", *url)
}

// =============================================================================
// Helper stubs with configurable behavior for expanded tests
// =============================================================================

type stubSubscriptionGatewayWithPlans struct {
	stubSubscriptionGateway
	plans []gateway.PlanModel
}

func (s *stubSubscriptionGatewayWithPlans) ListPlans(_ context.Context) ([]gateway.PlanModel, error) {
	return s.plans, s.err
}

type stubWebhookGatewayWithResult struct {
	processEventResult *gateway.WebhookResult
}

func (s *stubWebhookGatewayWithResult) ProcessEvent(_ context.Context, _ []byte, _ string) (*gateway.WebhookResult, error) {
	return s.processEventResult, nil
}

type stubWebhookGatewayWithError struct {
	err error
}

func (s *stubWebhookGatewayWithError) ProcessEvent(_ context.Context, _ []byte, _ string) (*gateway.WebhookResult, error) {
	return nil, s.err
}

type stubWebhookEventRepositoryWithError struct {
	stubWebhookEventRepository
	tryClaimErr error
}

func (s *stubWebhookEventRepositoryWithError) TryClaim(_ context.Context, _ *entities.WebhookEvent) error {
	return s.tryClaimErr
}

type stubPaymentRepositoryWithErr struct {
	stubPaymentRepository
	upsertErr error
}

func (s *stubPaymentRepositoryWithErr) Upsert(_ context.Context, _ *entities.Payment) error {
	return s.upsertErr
}

type stubCacheClientWithTracker struct {
	cachedKey   string
	cachedValue any
	cachedTTL   time.Duration
	removedKey  string
	getValue    string
	getErr      error
	setErr      error
	removeErr   error
	getCalls    int
	setCalls    int
	removeCalls int
}

func (s *stubCacheClientWithTracker) Get(_ context.Context, _ string) (string, error) {
	s.getCalls++
	return s.getValue, s.getErr
}

func (s *stubCacheClientWithTracker) Set(_ context.Context, key string, value any, ttl time.Duration) error {
	s.setCalls++
	s.cachedKey = key
	s.cachedValue = value
	s.cachedTTL = ttl
	return s.setErr
}

func (s *stubCacheClientWithTracker) Remove(_ context.Context, key string) error {
	s.removeCalls++
	s.removedKey = key
	return s.removeErr
}

type stubNotificationServiceWithTracker struct {
	stubNotificationService
	pushCalled bool
	pushUsers  uuid.UUIDs
	pushTitle  string
	pushBody   string
}

func (s *stubNotificationServiceWithTracker) PushSync(_ context.Context, users uuid.UUIDs, titleKey, bodyKey string, _ ...string) error {
	s.pushCalled = true
	s.pushUsers = users
	s.pushTitle = titleKey
	s.pushBody = bodyKey
	return nil
}

type testSubscriptionRepositoryWithUpsertErr struct {
	testSubscriptionRepository
	upsertErr error
}

func (r *testSubscriptionRepositoryWithUpsertErr) Upsert(_ context.Context, _ *entities.Subscription) error {
	return r.upsertErr
}

// =============================================================================
// EnsureStripeCustomer Tests (via Create method)
// =============================================================================

// testAccountRepositoryWithTracker wraps testAccountRepository and tracks update calls
type testAccountRepositoryWithTracker struct {
	testAccountRepository
	updateCalled    bool
	updatedWithCust bool
	customerID      string
}

func (r *testAccountRepositoryWithTracker) Update(_ context.Context, acc *entities.Account) error {
	r.updateCalled = true
	if acc.StripeCustomerId != nil && *acc.StripeCustomerId != "" {
		r.updatedWithCust = true
		r.customerID = *acc.StripeCustomerId
		r.account = acc
	}
	return nil
}

func (r *testAccountRepositoryWithTracker) Transaction(_ context.Context, fn func(context.Context, repositories.AccountRepository) error) error {
	return fn(context.Background(), r)
}

// stubCustomerGatewayWithTracker tracks Create calls
type stubCustomerGatewayWithTracker struct {
	stubCustomerGateway
	createCalled bool
}

func (s *stubCustomerGatewayWithTracker) Create(_ context.Context, _, _, _, _ string) (string, error) {
	s.createCalled = true
	return s.stubCustomerGateway.Create(context.Background(), "", "", "", "")
}

func TestSubscriptionService_Create_EnsureStripeCustomer_NoExistingCustomer_Succeeds(t *testing.T) {
	userID := uuid.New()
	stripeCustomerID := "cus_new123"
	trainerID := uuid.New()

	// Setup account WITHOUT stripe customer ID (needs to be created)
	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: nil,
		IsEmailConfirmed: true,
		Country:          "US",
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	accounts := &testAccountRepositoryWithTracker{
		testAccountRepository: testAccountRepository{account: account},
	}
	custGateway := &stubCustomerGateway{
		customerID: stripeCustomerID,
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway:      custGateway,
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         accounts,
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly",
	}

	url, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	assert.NotNil(t, url)
	assert.True(t, accounts.updatedWithCust, "Account should have been updated with customer ID")
	assert.Equal(t, stripeCustomerID, accounts.customerID)
}

func TestSubscriptionService_Create_EnsureStripeCustomer_CustomerGatewayFails_ReturnsError(t *testing.T) {
	userID := uuid.New()
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: nil,
		IsEmailConfirmed: true,
		Country:          "US",
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			err: errors.New("stripe API error"),
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly",
	}

	_, err := svc.Create(context.Background(), cmd)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "stripe API error")
}

func TestSubscriptionService_Create_EnsureStripeCustomer_UpdateAccountFails_ReturnsError(t *testing.T) {
	userID := uuid.New()
	stripeCustomerID := "cus_new123"
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: nil,
		IsEmailConfirmed: true,
		Country:          "US",
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	accounts := &testAccountRepository{
		account: account,
		err:     errors.New("database error"),
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: stripeCustomerID,
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         accounts,
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly",
	}

	_, err := svc.Create(context.Background(), cmd)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestSubscriptionService_Create_EnsureStripeCustomer_GetAccountForUpdateFails_ReturnsError(t *testing.T) {
	userID := uuid.New()
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: nil,
		IsEmailConfirmed: true,
		Country:          "US",
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	accounts := &testAccountRepository{
		account: account,
		err:     errors.New("lock timeout"),
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway: &stubCustomerGateway{
			customerID: "cus_test123",
		},
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         accounts,
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly",
	}

	_, err := svc.Create(context.Background(), cmd)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "lock timeout")
}

func TestSubscriptionService_Create_EnsureStripeCustomer_ExistingCustomer_ReusesCustomer(t *testing.T) {
	userID := uuid.New()
	existingCustomerID := "cus_existing123"
	trainerID := uuid.New()

	account := &entities.Account{
		Id:               userID,
		Email:            "trainer@example.com",
		Type:             entities.TrainerAccount,
		StripeCustomerId: &existingCustomerID,
		IsEmailConfirmed: true,
		Country:          "US",
	}

	currentUser := &shared.CurrentUser{
		Id:   userID,
		Type: entities.TrainerAccount,
	}

	trainer := &entities.Trainer{
		Id:        trainerID,
		FirstName: "Test",
		LastName:  "Trainer",
	}

	custGateway := &stubCustomerGatewayWithTracker{
		stubCustomerGateway: stubCustomerGateway{customerID: "cus_new123"},
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{
			user:    currentUser,
			trainer: trainer,
		},
		subGateway: &stubSubscriptionGateway{
			checkoutURL: "https://checkout.stripe.com/test",
		},
		custGateway:      custGateway,
		webhookGateway:   &stubWebhookGateway{},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		paymentRepo:      &stubPaymentRepository{},
		webhookEventRepo: &stubWebhookEventRepository{},
		accounts:         &testAccountRepository{account: account},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	cmd := &commands.CreateSubscriptionCommand{
		Plan: "pro_monthly",
	}

	url, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	assert.NotNil(t, url)
	assert.False(t, custGateway.createCalled, "Customer should NOT have been created when one already exists")
}

// =============================================================================
// GetPlans Tests
// =============================================================================

func TestSubscriptionService_GetPlans_ReturnsFiveTierPlanCatalog(t *testing.T) {
	stripePlans := []gateway.PlanModel{
		{Name: "starter", Amount: 3000, Currency: "eur", Interval: "month", ClientLimit: 10},
		{Name: "pro", Amount: 7000, Currency: "eur", Interval: "month", ClientLimit: 25},
		{Name: "business", Amount: 14000, Currency: "eur", Interval: "month", ClientLimit: 50},
		{Name: "elite", Amount: 20000, Currency: "eur", Interval: "month", ClientLimit: 75},
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}},
		subGateway: &stubSubscriptionGatewayWithPlans{
			plans: stripePlans,
		},
		logger: &testLogger{},
	}

	result, err := svc.GetPlans(context.Background())
	require.NoError(t, err)

	planDTOs, ok := result.([]dtos.PlanDTO)
	require.True(t, ok, "result should be []PlanDTO")

	assert.Equal(t, []dtos.PlanDTO{
		{Name: "free", Amount: 0, Currency: "eur", Interval: "month", ClientLimit: 3},
		{Name: "starter", Amount: 3000, Currency: "eur", Interval: "month", ClientLimit: 10},
		{Name: "pro", Amount: 7000, Currency: "eur", Interval: "month", ClientLimit: 25},
		{Name: "business", Amount: 14000, Currency: "eur", Interval: "month", ClientLimit: 50},
		{Name: "elite", Amount: 20000, Currency: "eur", Interval: "month", ClientLimit: 75},
	}, planDTOs)
}

func TestSubscriptionService_GetPlans_OrderedByClientLimit_RegardlessOfStripeOrder(t *testing.T) {
	// Stripe ListPlans does not guarantee order. The mobile renders the
	// returned array verbatim, so the response must always be
	// Free → Starter → Pro → Business → Elite. Feed Stripe plans in a
	// scrambled order and assert the output is still sorted ascending by
	// ClientLimit.
	stripePlans := []gateway.PlanModel{
		{Name: "elite", Amount: 20000, Currency: "eur", Interval: "month", ClientLimit: 75},
		{Name: "starter", Amount: 3000, Currency: "eur", Interval: "month", ClientLimit: 10},
		{Name: "business", Amount: 14000, Currency: "eur", Interval: "month", ClientLimit: 50},
		{Name: "pro", Amount: 7000, Currency: "eur", Interval: "month", ClientLimit: 25},
	}

	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}},
		subGateway:  &stubSubscriptionGatewayWithPlans{plans: stripePlans},
		logger:      &testLogger{},
	}

	result, err := svc.GetPlans(context.Background())
	require.NoError(t, err)

	planDTOs, ok := result.([]dtos.PlanDTO)
	require.True(t, ok, "result should be []PlanDTO")

	assert.Equal(t, []dtos.PlanDTO{
		{Name: "free", Amount: 0, Currency: "eur", Interval: "month", ClientLimit: 3},
		{Name: "starter", Amount: 3000, Currency: "eur", Interval: "month", ClientLimit: 10},
		{Name: "pro", Amount: 7000, Currency: "eur", Interval: "month", ClientLimit: 25},
		{Name: "business", Amount: 14000, Currency: "eur", Interval: "month", ClientLimit: 50},
		{Name: "elite", Amount: 20000, Currency: "eur", Interval: "month", ClientLimit: 75},
	}, planDTOs)
}

func TestSubscriptionService_GetPlans_Success(t *testing.T) {
	tests := []struct {
		name        string
		plans       []gateway.PlanModel
		plansErr    error
		wantErr     bool
		errContains string
	}{
		{
			name: "returns plans successfully",
			plans: []gateway.PlanModel{
				{
					Name:     "Pro Monthly",
					Amount:   2999,
					Currency: "usd",
					Interval: "month",
				},
				{
					Name:     "Pro Yearly",
					Amount:   29999,
					Currency: "usd",
					Interval: "year",
				},
			},
			wantErr: false,
		},
		{
			name:    "returns empty list when no plans",
			plans:   []gateway.PlanModel{},
			wantErr: false,
		},
		{
			name:        "gateway error is propagated",
			plans:       nil,
			plansErr:    errors.New("stripe API error"),
			wantErr:     true,
			errContains: "stripe API error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &SubscriptionService{
				currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}},
				subGateway: &stubSubscriptionGatewayWithPlans{
					stubSubscriptionGateway: stubSubscriptionGateway{err: tt.plansErr},
					plans:                   tt.plans,
				},
				logger: &testLogger{},
			}

			result, err := svc.GetPlans(context.Background())

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, result)
		})
	}
}

// =============================================================================
// Create Method - Error Path Tests
// =============================================================================

func TestSubscriptionService_Create_ErrorPaths(t *testing.T) {
	tests := []struct {
		name             string
		setupUser        func() *stubCurrentUserService
		setupAccount     func() *testAccountRepository
		setupGateway     func() *stubSubscriptionGateway
		setupCustGateway func() *stubCustomerGateway
		wantErr          bool
		errType          apperrors.ErrorType
		errCode          string
	}{
		{
			name: "current user retrieval fails",
			setupUser: func() *stubCurrentUserService {
				return &stubCurrentUserService{
					err: errors.New("authentication failed"),
				}
			},
			setupAccount: func() *testAccountRepository {
				return &testAccountRepository{}
			},
			setupGateway: func() *stubSubscriptionGateway {
				return &stubSubscriptionGateway{}
			},
			setupCustGateway: func() *stubCustomerGateway {
				return &stubCustomerGateway{}
			},
			wantErr: true,
		},
		{
			name: "account retrieval fails",
			setupUser: func() *stubCurrentUserService {
				return &stubCurrentUserService{
					user: &shared.CurrentUser{
						Id:   uuid.New(),
						Type: entities.TrainerAccount,
					},
				}
			},
			setupAccount: func() *testAccountRepository {
				return &testAccountRepository{
					err: errors.New("account not found"),
				}
			},
			setupGateway: func() *stubSubscriptionGateway {
				return &stubSubscriptionGateway{}
			},
			setupCustGateway: func() *stubCustomerGateway {
				return &stubCustomerGateway{}
			},
			wantErr: true,
		},
		{
			name: "trainer retrieval fails",
			setupUser: func() *stubCurrentUserService {
				userID := uuid.New()
				_ = "cus_test123" // stripeCustomerID - unused in this test
				return &stubCurrentUserService{
					user: &shared.CurrentUser{
						Id:   userID,
						Type: entities.TrainerAccount,
					},
					err: errors.New("trainer not found"),
				}
			},
			setupAccount: func() *testAccountRepository {
				userID := uuid.New()
				stripeCustomerID := "cus_test123"
				return &testAccountRepository{
					account: &entities.Account{
						Id:               userID,
						Email:            "trainer@example.com",
						Type:             entities.TrainerAccount,
						StripeCustomerId: &stripeCustomerID,
						IsEmailConfirmed: true,
					},
				}
			},
			setupGateway: func() *stubSubscriptionGateway {
				return &stubSubscriptionGateway{}
			},
			setupCustGateway: func() *stubCustomerGateway {
				return &stubCustomerGateway{}
			},
			wantErr: true,
		},
		{
			name: "checkout session creation fails",
			setupUser: func() *stubCurrentUserService {
				userID := uuid.New()
				return &stubCurrentUserService{
					user: &shared.CurrentUser{
						Id:   userID,
						Type: entities.TrainerAccount,
					},
					trainer: &entities.Trainer{
						Id:        uuid.New(),
						FirstName: "Test",
						LastName:  "Trainer",
					},
				}
			},
			setupAccount: func() *testAccountRepository {
				userID := uuid.New()
				stripeCustomerID := "cus_test123"
				return &testAccountRepository{
					account: &entities.Account{
						Id:               userID,
						Email:            "trainer@example.com",
						Type:             entities.TrainerAccount,
						StripeCustomerId: &stripeCustomerID,
						IsEmailConfirmed: true,
					},
				}
			},
			setupGateway: func() *stubSubscriptionGateway {
				return &stubSubscriptionGateway{
					err: errors.New("checkout session creation failed"),
				}
			},
			setupCustGateway: func() *stubCustomerGateway {
				return &stubCustomerGateway{}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &SubscriptionService{
				currentUser:      tt.setupUser(),
				subGateway:       tt.setupGateway(),
				custGateway:      tt.setupCustGateway(),
				webhookGateway:   &stubWebhookGateway{},
				subscriptionRepo: &testSubscriptionRepository{},
				paymentRepo:      &stubPaymentRepository{},
				webhookEventRepo: &stubWebhookEventRepository{},
				accounts:         tt.setupAccount(),
				dCache:           &stubCacheClient{},
				notif:            &stubNotificationService{},
				logger:           &testLogger{},
			}

			cmd := &commands.CreateSubscriptionCommand{
				Plan: "pro_monthly",
			}

			_, err := svc.Create(context.Background(), cmd)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// =============================================================================
// ProcessWebhook Tests
// =============================================================================

func TestSubscriptionService_ProcessWebhook_EventAlreadyProcessed_Succeeds(t *testing.T) {
	webhookEventRepo := &stubWebhookEventRepositoryWithError{
		tryClaimErr: repositories.ErrEventAlreadyProcessed,
	}

	webhookGateway := &stubWebhookGatewayWithResult{
		processEventResult: &gateway.WebhookResult{
			EventID:   "evt_test123",
			EventType: "customer.subscription.created",
		},
	}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: webhookEventRepo,
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      &stubPaymentRepository{},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "sig_test123"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	assert.NoError(t, err)
}

func TestSubscriptionService_ProcessWebhook_ProcessEventFails_ReturnsError(t *testing.T) {
	webhookGateway := &stubWebhookGatewayWithError{
		err: errors.New("invalid signature"),
	}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: &stubWebhookEventRepository{},
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      &stubPaymentRepository{},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "invalid_sig"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid signature")
}

func TestSubscriptionService_ProcessWebhook_ClaimEventFails_ReturnsError(t *testing.T) {
	webhookGateway := &stubWebhookGatewayWithResult{
		processEventResult: &gateway.WebhookResult{
			EventID:   "evt_test123",
			EventType: "customer.subscription.created",
		},
	}

	webhookEventRepo := &stubWebhookEventRepositoryWithError{
		tryClaimErr: errors.New("database connection failed"),
	}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: webhookEventRepo,
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      &stubPaymentRepository{},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "sig_test123"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database connection failed")
}

func TestSubscriptionService_ProcessWebhook_SubscriptionPersistenceFails_ReturnsError(t *testing.T) {
	userID := uuid.New()
	webhookGateway := &stubWebhookGatewayWithResult{
		processEventResult: &gateway.WebhookResult{
			EventID:   "evt_test123",
			EventType: "customer.subscription.created",
			Subscription: &entities.Subscription{
				ID:     uuid.New(),
				UserID: userID,
				Plan:   "pro_monthly",
				Status: entities.SubscriptionStatusActive,
			},
		},
	}

	subscriptionRepo := &testSubscriptionRepositoryWithUpsertErr{
		upsertErr: errors.New("database write failed"),
	}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: &stubWebhookEventRepository{},
		subscriptionRepo: subscriptionRepo,
		paymentRepo:      &stubPaymentRepository{},
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "sig_test123"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database write failed")
}

func TestSubscriptionService_ProcessWebhook_PaymentPersistenceFails_ReturnsError(t *testing.T) {
	userID := uuid.New()
	webhookGateway := &stubWebhookGatewayWithResult{
		processEventResult: &gateway.WebhookResult{
			EventID:   "evt_test123",
			EventType: "payment_intent.succeeded",
			Payment: &entities.Payment{
				ID:     uuid.New(),
				UserID: userID,
				Status: entities.PaymentStatusSucceeded,
			},
		},
	}

	paymentRepo := &stubPaymentRepositoryWithErr{
		upsertErr: errors.New("payment database write failed"),
	}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: &stubWebhookEventRepository{},
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      paymentRepo,
		dCache:           &stubCacheClient{},
		notif:            &stubNotificationService{},
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "sig_test123"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "payment database write failed")
}

func TestSubscriptionService_ProcessWebhook_WithSubscription_Success(t *testing.T) {
	userID := uuid.New()
	subID := uuid.New()
	futureTime := time.Now().Add(30 * 24 * time.Hour)

	webhookGateway := &stubWebhookGatewayWithResult{
		processEventResult: &gateway.WebhookResult{
			EventID:   "evt_test123",
			EventType: "customer.subscription.created",
			Subscription: &entities.Subscription{
				ID:               subID,
				UserID:           userID,
				Plan:             "pro_monthly",
				Status:           entities.SubscriptionStatusActive,
				CurrentPeriodEnd: &futureTime,
			},
		},
	}

	dCache := &stubCacheClientWithTracker{}
	notif := &stubNotificationServiceWithTracker{}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: &stubWebhookEventRepository{},
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      &stubPaymentRepository{},
		dCache:           dCache,
		notif:            notif,
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "sig_test123"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	assert.NoError(t, err)
	assert.Equal(t, ComposeSubActivityCacheKey(userID.String()), dCache.removedKey)
	assert.True(t, notif.pushCalled)
	assert.Equal(t, userID, notif.pushUsers[0])
}

func TestSubscriptionService_ProcessWebhook_WithPayment_Success(t *testing.T) {
	userID := uuid.New()
	paymentID := uuid.New()

	webhookGateway := &stubWebhookGatewayWithResult{
		processEventResult: &gateway.WebhookResult{
			EventID:   "evt_test456",
			EventType: "payment_intent.succeeded",
			Payment: &entities.Payment{
				ID:     paymentID,
				UserID: userID,
				Status: entities.PaymentStatusSucceeded,
			},
		},
	}

	notif := &stubNotificationServiceWithTracker{}

	svc := &SubscriptionService{
		webhookGateway:   webhookGateway,
		webhookEventRepo: &stubWebhookEventRepository{},
		subscriptionRepo: &testSubscriptionRepository{},
		paymentRepo:      &stubPaymentRepository{},
		dCache:           &stubCacheClient{},
		notif:            notif,
		logger:           &testLogger{},
	}

	payload := []byte(`{"test": "data"}`)
	signature := "sig_test456"

	err := svc.ProcessWebhook(context.Background(), payload, signature)

	assert.NoError(t, err)
	assert.True(t, notif.pushCalled)
	assert.Equal(t, userID, notif.pushUsers[0])
}

// =============================================================================
// CheckIsSubscriptionActive Tests
// =============================================================================

func TestSubscriptionService_CheckIsSubscriptionActive_ClientAccount_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.ClientAccount,
		},
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{},
		dCache:           &stubCacheClient{},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_FreeAccess_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:            userID,
			Type:          entities.TrainerAccount,
			HasFreeAccess: true,
		},
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{},
		dCache:           &stubCacheClient{},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_NoSubscription_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_ExpiredSubscriptionFallsBackToFree_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	pastTime := time.Now().Add(-1 * time.Hour)
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	expiredSub := &entities.Subscription{
		ID:               uuid.New(),
		UserID:           userID,
		Plan:             "pro_monthly",
		Status:           entities.SubscriptionStatusActive,
		CurrentPeriodEnd: &pastTime,
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{latestActive: expiredSub},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_CacheMiss_ActiveSubscription_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	futureTime := time.Now().Add(30 * 24 * time.Hour)

	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	activeSub := &entities.Subscription{
		ID:               uuid.New(),
		UserID:           userID,
		Plan:             "pro_monthly",
		Status:           entities.SubscriptionStatusActive,
		CurrentPeriodEnd: &futureTime,
	}

	dCache := &stubCacheClientWithTracker{}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{latestActive: activeSub},
		dCache:           dCache,
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_ReferralTrial_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	svc := &SubscriptionService{
		currentUser:  currentUser,
		referralRepo: &testReferralRepository{activeTrial: entities.NewTrainerReferral(uuid.New(), userID, "AFF12345", time.Now().UTC())},
		logger:       &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_NoSubscriptionRepositoryEntry_ReturnsTrue(t *testing.T) {
	userID := uuid.New()

	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_PeriodEndedFallsBackToFree_ReturnsTrue(t *testing.T) {
	userID := uuid.New()
	pastTime := time.Now().Add(-1 * time.Hour)

	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	expiredSub := &entities.Subscription{
		ID:               uuid.New(),
		UserID:           userID,
		Plan:             "pro_monthly",
		Status:           entities.SubscriptionStatusActive,
		CurrentPeriodEnd: &pastTime,
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{latestActive: expiredSub},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_NoPeriodEndFallsBackToFree_ReturnsTrue(t *testing.T) {
	userID := uuid.New()

	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	subWithoutPeriod := &entities.Subscription{
		ID:               uuid.New(),
		UserID:           userID,
		Plan:             "pro_monthly",
		Status:           entities.SubscriptionStatusActive,
		CurrentPeriodEnd: nil,
	}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{latestActive: subWithoutPeriod},
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
}

func TestSubscriptionService_CheckIsSubscriptionActive_FreeTierDoesNotBlockGrandfatheredClientCounts(t *testing.T) {
	tests := []struct {
		name        string
		activeCount int
	}{
		{name: "zero active clients is free", activeCount: 0},
		{name: "one active client is free", activeCount: 1},
		{name: "two active clients is free", activeCount: 2},
		{name: "three active clients is free", activeCount: 3},
		{name: "four existing active clients remains accessible", activeCount: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			currentUser := &stubCurrentUserService{
				user: &shared.CurrentUser{
					Id:   userID,
					Type: entities.TrainerAccount,
				},
			}
			contractRepo := &subscriptionContractRepositoryStub{activeCount: tt.activeCount}

			svc := &SubscriptionService{
				currentUser:      currentUser,
				subscriptionRepo: &testSubscriptionRepository{},
				contractRepo:     contractRepo,
				dCache:           &stubCacheClient{},
				logger:           &testLogger{},
			}

			isActive, err := svc.CheckIsSubscriptionActive(context.Background())

			assert.NoError(t, err)
			assert.True(t, isActive)
			assert.Equal(t, 0, contractRepo.countActiveCalls)
		})
	}
}

func TestSubscriptionService_CheckIsSubscriptionActive_CacheHitAvoidsRepositories(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}
	dCache := &stubCacheClientWithTracker{getValue: "true"}
	subRepo := &testSubscriptionRepository{}
	contractRepo := &subscriptionContractRepositoryStub{activeCount: 4}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: subRepo,
		contractRepo:     contractRepo,
		dCache:           dCache,
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
	assert.Equal(t, 1, dCache.getCalls)
	assert.Equal(t, 0, subRepo.getLatestActiveCalls)
	assert.Equal(t, 0, contractRepo.countActiveCalls)
	assert.Equal(t, 0, dCache.setCalls)
}

func TestSubscriptionService_CheckIsSubscriptionActive_CacheMissStoresFreeTierResult(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}
	dCache := &stubCacheClientWithTracker{}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 2},
		dCache:           dCache,
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
	assert.Equal(t, ComposeSubActivityCacheKey(userID.String()), dCache.cachedKey)
	assert.Equal(t, "true", dCache.cachedValue)
	assert.Equal(t, time.Hour, dCache.cachedTTL)
}

func TestSubscriptionService_CheckIsSubscriptionActive_CacheErrorsDoNotBlockCalculation(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}
	dCache := &stubCacheClientWithTracker{
		getErr: errors.New("cache unavailable"),
		setErr: errors.New("cache write unavailable"),
	}
	contractRepo := &subscriptionContractRepositoryStub{activeCount: 1}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{},
		contractRepo:     contractRepo,
		dCache:           dCache,
		logger:           &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
	assert.Equal(t, 1, dCache.getCalls)
	assert.Equal(t, 1, dCache.setCalls)
	assert.Equal(t, 0, contractRepo.countActiveCalls)
}

func TestSubscriptionService_CheckIsSubscriptionActive_DoesNotCountContracts(t *testing.T) {
	userID := uuid.New()
	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}
	dCache := &stubCacheClientWithTracker{}

	svc := &SubscriptionService{
		currentUser:      currentUser,
		subscriptionRepo: &testSubscriptionRepository{},
		contractRepo: &subscriptionContractRepositoryStub{
			countErr: errors.New("count failed"),
		},
		dCache: dCache,
		logger: &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.NoError(t, err)
	assert.True(t, isActive)
	assert.Equal(t, 1, dCache.setCalls)
}

func TestSubscriptionService_GetPlanForTrainer_NoSubscription_ReturnsFree(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		logger:           &testLogger{},
	}

	plan, err := svc.GetPlanForTrainer(context.Background(), trainerID)
	require.NoError(t, err)
	assert.Equal(t, "free", plan)
}

func TestSubscriptionService_GetPlanForTrainer_ActiveSubscription_ReturnsPlan(t *testing.T) {
	trainerID := uuid.New()
	sub := &entities.Subscription{
		ID:     uuid.New(),
		UserID: trainerID,
		Plan:   "pro",
		Status: entities.SubscriptionStatusActive,
	}
	svc := &SubscriptionService{
		subscriptionRepo: &testSubscriptionRepository{latestActive: sub},
		logger:           &testLogger{},
	}

	plan, err := svc.GetPlanForTrainer(context.Background(), trainerID)
	require.NoError(t, err)
	assert.Equal(t, "pro", plan)
}

func TestSubscriptionService_GetPlanForTrainer_ReferralTrial_ReturnsPro(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		referralRepo:     &testReferralRepository{activeTrial: entities.NewTrainerReferral(uuid.New(), trainerID, "AFF12345", time.Now().UTC())},
		logger:           &testLogger{},
	}

	plan, err := svc.GetPlanForTrainer(context.Background(), trainerID)
	require.NoError(t, err)
	assert.Equal(t, "pro", plan)
}

func TestSubscriptionService_GetTrainerClientLimit_FreePlan_ReturnsUsage(t *testing.T) {
	trainerID := uuid.New()
	contractRepo := &subscriptionContractRepositoryStub{activeCount: 2}
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     contractRepo,
		logger:           &testLogger{},
	}

	result, err := svc.GetTrainerClientLimit(context.Background())

	require.NoError(t, err)
	assert.Equal(t, &dtos.TrainerClientLimitDTO{
		Plan:               "free",
		CurrentClientCount: 2,
		MaxAllowed:         3,
	}, result)
	assert.Equal(t, 1, contractRepo.countActiveCalls)
}

func TestSubscriptionService_GetTrainerClientLimit_PaidPlan_ReturnsPlanLimit(t *testing.T) {
	trainerID := uuid.New()
	contractRepo := &subscriptionContractRepositoryStub{activeCount: 9}
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: &entities.Subscription{
			ID:     uuid.New(),
			UserID: trainerID,
			Plan:   "starter",
			Status: entities.SubscriptionStatusActive,
		}},
		contractRepo: contractRepo,
		logger:       &testLogger{},
	}

	result, err := svc.GetTrainerClientLimit(context.Background())

	require.NoError(t, err)
	assert.Equal(t, &dtos.TrainerClientLimitDTO{
		Plan:               "starter",
		CurrentClientCount: 9,
		MaxAllowed:         10,
	}, result)
}

func TestSubscriptionService_GetTrainerClientLimit_ReferralTrial_ReturnsProLimit(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		referralRepo:     &testReferralRepository{activeTrial: entities.NewTrainerReferral(uuid.New(), trainerID, "AFF12345", time.Now().UTC())},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 4},
		logger:           &testLogger{},
	}

	result, err := svc.GetTrainerClientLimit(context.Background())

	require.NoError(t, err)
	assert.Equal(t, &dtos.TrainerClientLimitDTO{
		Plan:               "pro",
		CurrentClientCount: 4,
		MaxAllowed:         25,
	}, result)
}

func TestSubscriptionService_GetTrainerClientLimit_ClientAccount_ReturnsForbidden(t *testing.T) {
	clientID := uuid.New()
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount}},
		logger:      &testLogger{},
	}

	result, err := svc.GetTrainerClientLimit(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrTrainerOnlyAction, appErr.Code)
}

func TestSubscriptionService_GetTrainerClientLimit_CountActiveContractsFails(t *testing.T) {
	trainerID := uuid.New()
	countErr := errors.New("count failed")
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{countErr: countErr},
		logger:           &testLogger{},
	}

	result, err := svc.GetTrainerClientLimit(context.Background())

	require.ErrorIs(t, err, countErr)
	assert.Nil(t, result)
}

func TestSubscriptionService_GetTrainerClientLimit_HasFreeAccess_ReturnsUnlimited(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{
			Id:            trainerID,
			Type:          entities.TrainerAccount,
			HasFreeAccess: true,
		}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 12},
		logger:           &testLogger{},
	}

	result, err := svc.GetTrainerClientLimit(context.Background())

	require.NoError(t, err)
	assert.Equal(t, &dtos.TrainerClientLimitDTO{
		Plan:               "free",
		CurrentClientCount: 12,
		MaxAllowed:         -1,
		HasFreeAccess:      true,
	}, result)
}

func TestSubscriptionService_GetPlans_AthleteAccount_ReturnsForbidden(t *testing.T) {
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount}},
		subGateway:  &stubSubscriptionGatewayWithPlans{},
		logger:      &testLogger{},
	}

	result, err := svc.GetPlans(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrTrainerOnlyAction, appErr.Code)
}

func TestSubscriptionService_GetSubscriptionStatus_FreePlan_NoSubscription(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 2},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "free", result.Plan)
	assert.Equal(t, "free", result.SubscriptionStatus)
	assert.True(t, result.IsActive)
	assert.False(t, result.IsTrial)
	assert.False(t, result.RequiresUpgrade)
	assert.Equal(t, 2, result.CurrentClientCount)
	assert.Equal(t, 3, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_OverFreeLimit_RequiresUpgrade(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 5},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "free", result.Plan)
	assert.Equal(t, "free", result.SubscriptionStatus)
	// Grandfathered trainer: active count exceeds the Free cap. They retain
	// access to existing contracts (IsActive=true) but the mobile sees the
	// upgrade-hint signal so it can prompt them to upgrade.
	assert.True(t, result.IsActive)
	assert.True(t, result.RequiresUpgrade)
	assert.Equal(t, 5, result.CurrentClientCount)
	assert.Equal(t, 3, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_HasFreeAccess_OverProCap_DoesNotRequireUpgrade(t *testing.T) {
	// An admin-granted HasFreeAccess trainer reports Plan="pro" with the
	// Pro cap (25), but they bypass all caps. Even with >25 active contracts,
	// RequiresUpgrade must stay false -- showing the upgrade hint to a
	// HasFreeAccess trainer is incorrect since they cannot upgrade anyway
	// (the grant overrides plan limits).
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount, HasFreeAccess: true}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 30},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "pro", result.Plan)
	assert.True(t, result.IsActive)
	assert.True(t, result.HasFreeAccess)
	assert.False(t, result.RequiresUpgrade)
	assert.Equal(t, 30, result.CurrentClientCount)
	assert.Equal(t, 25, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_FreeTier_UnderCap_AllowsAccess(t *testing.T) {
	// Lock in AC #2/#3 of #191: an unpaid trainer under the Free cap reports
	// as a first-class active state so the mobile does not render the paywall.
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 0},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "free", result.Plan)
	assert.Equal(t, "free", result.SubscriptionStatus)
	assert.True(t, result.IsActive)
	assert.False(t, result.IsTrial)
	assert.False(t, result.HasFreeAccess)
	assert.False(t, result.RequiresUpgrade)
	assert.Equal(t, 0, result.CurrentClientCount)
	assert.Equal(t, 3, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_ActiveSubscription(t *testing.T) {
	trainerID := uuid.New()
	periodEnd := time.Now().UTC().Add(15 * 24 * time.Hour)
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: &entities.Subscription{
			ID:               uuid.New(),
			UserID:           trainerID,
			Plan:             "starter",
			Status:           entities.SubscriptionStatusActive,
			CurrentPeriodEnd: &periodEnd,
		}},
		contractRepo: &subscriptionContractRepositoryStub{activeCount: 7},
		logger:       &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "starter", result.Plan)
	assert.Equal(t, "active", result.SubscriptionStatus)
	assert.True(t, result.IsActive)
	assert.False(t, result.IsTrial)
	assert.False(t, result.RequiresUpgrade)
	assert.NotNil(t, result.CurrentPeriodEnd)
	assert.Equal(t, 10, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_DowngradedPaidTier_OverLimit_RequiresUpgrade(t *testing.T) {
	// #203: a trainer who downgraded between paid tiers (e.g. Pro -> Starter)
	// keeps an active subscription on the lower tier but has more active
	// clients than the new tier's cap. Enforcement is forward-only: they
	// retain full access to existing contracts (IsActive=true) and the only
	// signal is the advisory RequiresUpgrade hint. No clients are suspended.
	trainerID := uuid.New()
	periodEnd := time.Now().UTC().Add(15 * 24 * time.Hour)
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: &entities.Subscription{
			ID:               uuid.New(),
			UserID:           trainerID,
			Plan:             "starter",
			Status:           entities.SubscriptionStatusActive,
			CurrentPeriodEnd: &periodEnd,
		}},
		contractRepo: &subscriptionContractRepositoryStub{activeCount: 15},
		logger:       &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "starter", result.Plan)
	assert.Equal(t, "active", result.SubscriptionStatus)
	assert.True(t, result.IsActive)
	assert.True(t, result.RequiresUpgrade)
	assert.Equal(t, 15, result.CurrentClientCount)
	assert.Equal(t, 10, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_ReferralTrial(t *testing.T) {
	trainerID := uuid.New()
	referral := entities.NewTrainerReferral(uuid.New(), trainerID, "AFF12345", time.Now().UTC())
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		referralRepo:     &testReferralRepository{activeTrial: referral},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 4},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "pro", result.Plan)
	assert.Equal(t, "trialing", result.SubscriptionStatus)
	assert.True(t, result.IsActive)
	assert.True(t, result.IsTrial)
	assert.False(t, result.RequiresUpgrade)
	assert.NotNil(t, result.TrialEndsAt)
	assert.Equal(t, 25, result.MaxAllowedClients)
}

func TestSubscriptionService_GetSubscriptionStatus_ReferralRepoError_ReturnsError(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		referralRepo:     &testReferralRepository{err: errors.New("db connection lost")},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 0},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "db connection lost")
}

func TestSubscriptionService_GetSubscriptionStatus_SubscriptionRepoError_ReturnsError(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{err: errors.New("db timeout")},
		contractRepo:     &subscriptionContractRepositoryStub{activeCount: 0},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "db timeout")
}

func TestSubscriptionService_GetSubscriptionStatus_ContractRepoError_ReturnsError(t *testing.T) {
	trainerID := uuid.New()
	svc := &SubscriptionService{
		currentUser:      &stubCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		subscriptionRepo: &testSubscriptionRepository{latestActive: nil},
		contractRepo:     &subscriptionContractRepositoryStub{stubContractRepository: stubContractRepository{}, countErr: errors.New("contract query failed")},
		logger:           &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "contract query failed")
}

func TestSubscriptionService_GetSubscriptionStatus_ClientAccount_ReturnsForbidden(t *testing.T) {
	clientID := uuid.New()
	svc := &SubscriptionService{
		currentUser: &stubCurrentUserService{user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount}},
		logger:      &testLogger{},
	}

	result, err := svc.GetSubscriptionStatus(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrTrainerOnlyAction, appErr.Code)
}

func TestSubscriptionService_MaybeConvertReferral_ActiveSubscriptionMarksConverted(t *testing.T) {
	trainerID := uuid.New()
	referralRepo := &testReferralRepository{
		latestUnconverted: entities.NewTrainerReferral(uuid.New(), trainerID, "AFF12345", time.Now().UTC()),
	}
	svc := &SubscriptionService{
		referralRepo: referralRepo,
		notif:        &stubNotificationService{},
		logger:       &testLogger{},
	}

	sub := &entities.Subscription{
		UserID:               trainerID,
		StripeSubscriptionID: "sub_123",
		Status:               entities.SubscriptionStatusActive,
	}

	svc.maybeConvertReferral(context.Background(), sub)

	assert.True(t, referralRepo.markConvertedCalled)
}

func TestSubscriptionService_MaybeConvertReferral_TrialingSubscriptionDoesNotConvert(t *testing.T) {
	trainerID := uuid.New()
	referralRepo := &testReferralRepository{
		latestUnconverted: entities.NewTrainerReferral(uuid.New(), trainerID, "AFF12345", time.Now().UTC()),
	}
	svc := &SubscriptionService{
		referralRepo: referralRepo,
		notif:        &stubNotificationService{},
		logger:       &testLogger{},
	}

	sub := &entities.Subscription{
		UserID:               trainerID,
		StripeSubscriptionID: "sub_123",
		Status:               entities.SubscriptionStatusTrialing,
	}

	svc.maybeConvertReferral(context.Background(), sub)

	assert.False(t, referralRepo.markConvertedCalled)
	assert.False(t, referralRepo.markExpiredCalled)
}

func TestSubscriptionService_MaybeConvertReferral_FailedSubscriptionMarksExpired(t *testing.T) {
	trainerID := uuid.New()
	referralRepo := &testReferralRepository{
		latestUnconverted: entities.NewTrainerReferral(uuid.New(), trainerID, "AFF12345", time.Now().UTC()),
	}
	svc := &SubscriptionService{
		referralRepo: referralRepo,
		notif:        &stubNotificationService{},
		logger:       &testLogger{},
	}

	sub := &entities.Subscription{
		UserID:               trainerID,
		StripeSubscriptionID: "sub_123",
		Status:               entities.SubscriptionStatusPastDue,
	}

	svc.maybeConvertReferral(context.Background(), sub)

	assert.False(t, referralRepo.markConvertedCalled)
	assert.True(t, referralRepo.markExpiredCalled)
}

func TestSubscriptionService_CheckIsSubscriptionActive_RepositoryError_ReturnsError(t *testing.T) {
	userID := uuid.New()

	currentUser := &stubCurrentUserService{
		user: &shared.CurrentUser{
			Id:   userID,
			Type: entities.TrainerAccount,
		},
	}

	svc := &SubscriptionService{
		currentUser: currentUser,
		subscriptionRepo: &testSubscriptionRepository{
			err: errors.New("database connection failed"),
		},
		logger: &testLogger{},
	}

	isActive, err := svc.CheckIsSubscriptionActive(context.Background())

	assert.Error(t, err)
	assert.False(t, isActive)
}

func (s *stubNotificationService) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (s *stubNotificationServiceWithTracker) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *stubNotificationService) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

func (r *subscriptionContractRepositoryStub) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *subscriptionContractRepositoryStub) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *subscriptionContractRepositoryStub) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
