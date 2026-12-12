package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"myfitnessgoals-api/internal/application/commands"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
)

type stubAccountRepository struct {
	accountByEmail *entities.Account
	accountByID    *entities.Account
	getByEmailErr  error
	getByIDErr     error
}

func (r *stubAccountRepository) Create(_ context.Context, _ *entities.Account) error { return nil }
func (r *stubAccountRepository) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return r.accountByEmail, r.getByEmailErr
}
func (r *stubAccountRepository) Update(_ context.Context, _ *entities.Account) error { return nil }
func (r *stubAccountRepository) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}
func (r *stubAccountRepository) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return r.accountByID, r.getByIDErr
}
func (r *stubAccountRepository) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}
func (r *stubAccountRepository) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}
func (r *stubAccountRepository) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}
func (r *stubAccountRepository) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}
func (r *stubAccountRepository) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}
func (r *stubAccountRepository) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}
func (r *stubAccountRepository) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}
func (r *stubAccountRepository) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}
func (r *stubAccountRepository) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}
func (r *stubAccountRepository) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}
func (r *stubAccountRepository) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (r *stubAccountRepository) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *stubAccountRepository) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *stubAccountRepository) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type stubSubscriptionRepository struct {
	latest *entities.Subscription
	err    error
	called bool
}

func (r *stubSubscriptionRepository) Create(_ context.Context, _ *entities.Subscription) error {
	return nil
}
func (r *stubSubscriptionRepository) Upsert(_ context.Context, _ *entities.Subscription) error {
	return nil
}
func (r *stubSubscriptionRepository) GetByID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) GetByStripeSubscriptionID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) GetByUserID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) GetLatestActiveByUserID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	r.called = true
	return r.latest, r.err
}
func (r *stubSubscriptionRepository) Update(_ context.Context, _ *entities.Subscription) error {
	return nil
}
func (r *stubSubscriptionRepository) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (r *stubSubscriptionRepository) ListByStatus(_ context.Context, _ entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) ListActiveSubscriptions(_ context.Context) ([]*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) GetActiveByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) GetLatestByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) GetSubscriptionStats(_ context.Context) (repositories.SubscriptionStats, error) {
	return repositories.SubscriptionStats{}, nil
}
func (r *stubSubscriptionRepository) ListSubscriptionsForReminder(_ context.Context, _ int) ([]*entities.Subscription, error) {
	return nil, nil
}
func (r *stubSubscriptionRepository) MarkReminderSent(_ context.Context, _ uuid.UUID) error {
	return nil
}

type stubAuthContractRepository struct {
	stubContractRepository
	activeCount int
	countErr    error
	called      bool
}

func (r *stubAuthContractRepository) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	r.called = true
	return r.activeCount, r.countErr
}

type stubReferralRepository struct {
	activeTrial *entities.TrainerReferral
	err         error
}

func (r *stubReferralRepository) Create(_ context.Context, _ *entities.TrainerReferral) error {
	return nil
}

func (r *stubReferralRepository) GetActiveTrialByTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (*entities.TrainerReferral, error) {
	return r.activeTrial, r.err
}

func (r *stubReferralRepository) GetActiveTrialsByReferredTrainerIDs(_ context.Context, _ []uuid.UUID, _ time.Time) (map[uuid.UUID]*entities.TrainerReferral, error) {
	return nil, nil
}

func (r *stubReferralRepository) GetLatestUnconvertedByReferredTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerReferral, error) {
	return nil, nil
}

func (r *stubReferralRepository) MarkConverted(_ context.Context, _ uuid.UUID, _ string, _ time.Time) error {
	return nil
}

func (r *stubReferralRepository) MarkExpired(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (r *stubReferralRepository) ExpireOverdueByAffiliateTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	return 0, nil
}

func (r *stubReferralRepository) GetByAffiliateTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int) ([]repositories.ReferralHistoryItem, int64, error) {
	return nil, 0, nil
}

func (r *stubReferralRepository) GetSummaryByAffiliateTrainerID(_ context.Context, _ uuid.UUID) (repositories.ReferralSummary, error) {
	return repositories.ReferralSummary{}, nil
}

func newVerifiedAccount(t *testing.T, email, accountType string) *entities.Account {
	t.Helper()
	acc, err := entities.NewAccount(email, fakePw("Strong"), accountType, "US", uuid.New(), true, true)
	assert.NoError(t, err)
	acc.IsEmailConfirmed = true
	return acc
}

func newAuthForSubscriptionTests(accountRepo repositories.AccountRepository, subRepo repositories.SubscriptionRepository, contractRepo repositories.TrainingContractRepository) *AuthService {
	return &AuthService{
		accountRepo:      accountRepo,
		subscriptionRepo: subRepo,
		contractRepo:     contractRepo,
		logger:           &testLogger{},
	}
}

func TestLogin_TrainerWithoutSubscription_Succeeds(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer1@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByEmail: trainer}
	subRepo := &stubSubscriptionRepository{latest: nil}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)

	result, err := svc.Login(context.Background(), &commands.LoginCommand{
		Email:    "trainer1@example.com",
		Password: fakePw("Strong"),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.AuthToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.False(t, subRepo.called)
}

func TestLogin_ClientWithoutSubscription_Succeeds(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	client := newVerifiedAccount(t, "client1@example.com", entities.ClientAccount)
	accountRepo := &stubAccountRepository{accountByEmail: client}
	subRepo := &stubSubscriptionRepository{latest: nil}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)

	result, err := svc.Login(context.Background(), &commands.LoginCommand{
		Email:    "client1@example.com",
		Password: fakePw("Strong"),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.AuthToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.False(t, subRepo.called)
}

func TestRefreshToken_TrainerWithoutSubscription_SucceedsAsFreePlan(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer2@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}
	subRepo := &stubSubscriptionRepository{latest: nil}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	assert.NoError(t, err)
	assert.NotEmpty(t, authToken)
	assert.True(t, subRepo.called)
}

func TestRefreshToken_TrainerWithThreeActiveClientsAndNoSubscription_Succeeds(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer-free@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}
	subRepo := &stubSubscriptionRepository{latest: nil}
	contractRepo := &stubAuthContractRepository{activeCount: 3}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, contractRepo)

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	assert.NoError(t, err)
	assert.NotEmpty(t, authToken)
	assert.True(t, subRepo.called)
	assert.False(t, contractRepo.called)
}

func TestRefreshToken_TrainerWithGrandfatheredClientsAndNoSubscription_Succeeds(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer-over-free@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}
	subRepo := &stubSubscriptionRepository{latest: nil}
	contractRepo := &stubAuthContractRepository{activeCount: 4}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, contractRepo)

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	assert.NoError(t, err)
	assert.NotEmpty(t, authToken)
	assert.True(t, subRepo.called)
	assert.False(t, contractRepo.called)
}

func TestRefreshToken_TrainerWithActiveSubscription_Succeeds(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer3@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}

	periodEnd := time.Now().UTC().Add(24 * time.Hour)
	subRepo := &stubSubscriptionRepository{
		latest: &entities.Subscription{
			UserID:           trainer.Id,
			CurrentPeriodEnd: &periodEnd,
			Status:           entities.SubscriptionStatusActive,
		},
	}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	assert.NoError(t, err)
	assert.NotEmpty(t, authToken)
	assert.True(t, subRepo.called)
}

func TestRefreshToken_TrainerWithActiveReferralTrial_Succeeds(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer4@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}
	subRepo := &stubSubscriptionRepository{latest: nil}
	referralRepo := &stubReferralRepository{
		activeTrial: entities.NewTrainerReferral(uuid.New(), trainer.Id, "AFF12345", time.Now().UTC()),
	}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)
	svc.referralRepo = referralRepo

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	assert.NoError(t, err)
	assert.NotEmpty(t, authToken)
	assert.False(t, subRepo.called)
}

func TestRefreshToken_ReferralLookupFailure_ReturnsDatabaseInternalError(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer5@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}
	subRepo := &stubSubscriptionRepository{latest: nil}
	referralRepo := &stubReferralRepository{err: errors.New("query failed")}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)
	svc.referralRepo = referralRepo

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	var appErr *apperrors.AppError
	assert.Error(t, err)
	assert.True(t, assert.ErrorAs(t, err, &appErr))
	assert.Equal(t, apperrors.ErrDatabaseError, appErr.Code)
	assert.Empty(t, authToken)
	assert.False(t, subRepo.called)
}

func TestRefreshToken_SubscriptionLookupFailure_ReturnsDatabaseInternalError(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	trainer := newVerifiedAccount(t, "trainer6@example.com", entities.TrainerAccount)
	accountRepo := &stubAccountRepository{accountByID: trainer}
	subRepo := &stubSubscriptionRepository{err: errors.New("query failed")}
	svc := newAuthForSubscriptionTests(accountRepo, subRepo, nil)

	_, refreshToken, err := utils.GenerateAuthTokenPairs(trainer.Id, string(trainer.Email), trainer.Type, trainer.HasFreeAccess)
	assert.NoError(t, err)

	authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{RefreshToken: refreshToken})

	var appErr *apperrors.AppError
	assert.Error(t, err)
	assert.True(t, assert.ErrorAs(t, err, &appErr))
	assert.Equal(t, apperrors.ErrDatabaseError, appErr.Code)
	assert.Empty(t, authToken)
	assert.True(t, subRepo.called)
}

var _ repositories.AccountRepository = (*stubAccountRepository)(nil)
var _ repositories.SubscriptionRepository = (*stubSubscriptionRepository)(nil)

func (r *stubAuthContractRepository) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubAuthContractRepository) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubAuthContractRepository) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
