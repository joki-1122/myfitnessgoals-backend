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

	"myfitnessgoals-api/internal/application/commands"
	shared "myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

// --- Test Stubs ---

type mockTrainerServiceCurrentUserService struct {
	user          *shared.CurrentUser
	getTrainer    *entities.Trainer
	getTrainerErr error
}

func (m *mockTrainerServiceCurrentUserService) Get(_ context.Context) (*shared.CurrentUser, error) {
	return m.user, nil
}

func (m *mockTrainerServiceCurrentUserService) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return m.getTrainer, m.getTrainerErr
}

func (m *mockTrainerServiceCurrentUserService) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type mockTrainerServiceAccountRepo struct {
	createErr       error
	createCalled    bool
	transactionErr  error
	uniqueViolation bool
	trainerRepo     *mockTrainerServiceTrainerRepo
	affiliateRepo   *mockTrainerServiceAffiliateRepo
	referralRepo    *mockTrainerServiceReferralRepo
	accountByID     *entities.Account
	createdAccount  *entities.Account
}

func (m *mockTrainerServiceAccountRepo) Create(_ context.Context, account *entities.Account) error {
	m.createCalled = true
	m.createdAccount = account
	if m.uniqueViolation {
		return &uniqueViolationError{}
	}
	return m.createErr
}

func (m *mockTrainerServiceAccountRepo) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return nil, nil
}

func (m *mockTrainerServiceAccountRepo) Update(_ context.Context, _ *entities.Account) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return m.accountByID, nil
}

func (m *mockTrainerServiceAccountRepo) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (m *mockTrainerServiceAccountRepo) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockTrainerServiceAccountRepo) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockTrainerServiceAccountRepo) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (m *mockTrainerServiceAccountRepo) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) TransactionWithTrainer(ctx context.Context, fn func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	if m.transactionErr != nil {
		return m.transactionErr
	}
	trainerRepo := m.trainerRepo
	if trainerRepo == nil {
		trainerRepo = &mockTrainerServiceTrainerRepo{}
	}
	return fn(ctx, m, trainerRepo)
}

func (m *mockTrainerServiceAccountRepo) TransactionWithTrainerAndReferral(ctx context.Context, fn func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	if m.transactionErr != nil {
		return m.transactionErr
	}
	trainerRepo := m.trainerRepo
	if trainerRepo == nil {
		trainerRepo = &mockTrainerServiceTrainerRepo{}
	}
	affiliateRepo := m.affiliateRepo
	if affiliateRepo == nil {
		affiliateRepo = &mockTrainerServiceAffiliateRepo{}
	}
	referralRepo := m.referralRepo
	if referralRepo == nil {
		referralRepo = &mockTrainerServiceReferralRepo{}
	}
	return fn(ctx, m, trainerRepo, affiliateRepo, referralRepo)
}

func (m *mockTrainerServiceAccountRepo) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockTrainerServiceAccountRepo) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockTrainerServiceAccountRepo) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockTrainerServiceAccountRepo) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type mockTrainerServiceTrainerRepo struct {
	trainer            *entities.Trainer
	createErr          error
	createCalled       bool
	trainers           []entities.Trainer
	totalCount         int64
	includeInternal    bool
	verificationStatus string
}

func (m *mockTrainerServiceTrainerRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (m *mockTrainerServiceTrainerRepo) Create(ctx context.Context, trainer *entities.Trainer) error {
	m.createCalled = true
	m.trainer = trainer
	return m.createErr
}

func (m *mockTrainerServiceTrainerRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (m *mockTrainerServiceTrainerRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	return m.trainer, nil
}

func (m *mockTrainerServiceTrainerRepo) GetPaginated(_ context.Context, page, pageSize int, _, verificationStatus, _ string, includeInternal bool, _ string) ([]entities.Trainer, int64, error) {
	m.includeInternal = includeInternal
	m.verificationStatus = verificationStatus
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= len(m.trainers) {
		return []entities.Trainer{}, m.totalCount, nil
	}
	if end > len(m.trainers) {
		end = len(m.trainers)
	}
	return m.trainers[start:end], m.totalCount, nil
}

func (m *mockTrainerServiceTrainerRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockTrainerServiceTrainerRepo) Update(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (m *mockTrainerServiceTrainerRepo) CountTotal(_ context.Context) (int64, error) {
	return m.totalCount, nil
}

func (m *mockTrainerServiceTrainerRepo) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (m *mockTrainerServiceTrainerRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (m *mockTrainerServiceTrainerRepo) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (m *mockTrainerServiceTrainerRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type mockTrainerServiceEmailSender struct {
	sendRegisterCalled bool
	sendRegisterErr    error
}

type mockTrainerServiceAffiliateRepo struct {
	affiliate *entities.TrainerAffiliate
}

func (m *mockTrainerServiceAffiliateRepo) Create(_ context.Context, _ *entities.TrainerAffiliate) error {
	return nil
}

func (m *mockTrainerServiceAffiliateRepo) GetByTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerAffiliate, error) {
	return m.affiliate, nil
}

func (m *mockTrainerServiceAffiliateRepo) GetByID(_ context.Context, _ uuid.UUID) (*entities.TrainerAffiliate, error) {
	return m.affiliate, nil
}

func (m *mockTrainerServiceAffiliateRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockTrainerServiceAffiliateRepo) GetByReferralCode(_ context.Context, _ string) (*entities.TrainerAffiliate, error) {
	return m.affiliate, nil
}

func (m *mockTrainerServiceAffiliateRepo) ExistsByReferralCode(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (m *mockTrainerServiceAffiliateRepo) Update(_ context.Context, _ *entities.TrainerAffiliate) error {
	return nil
}

func (m *mockTrainerServiceAffiliateRepo) GetAdminPaginated(_ context.Context, _, _ int, _, _ string) ([]repositories.AdminAffiliateInviteItem, int64, error) {
	return nil, 0, nil
}

type mockTrainerServiceReferralRepo struct {
	createErr    error
	createCalled bool
}

func (m *mockTrainerServiceReferralRepo) Create(_ context.Context, _ *entities.TrainerReferral) error {
	m.createCalled = true
	return m.createErr
}

func (m *mockTrainerServiceReferralRepo) GetActiveTrialByTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (*entities.TrainerReferral, error) {
	return nil, nil
}

func (m *mockTrainerServiceReferralRepo) GetActiveTrialsByReferredTrainerIDs(_ context.Context, _ []uuid.UUID, _ time.Time) (map[uuid.UUID]*entities.TrainerReferral, error) {
	return nil, nil
}

func (m *mockTrainerServiceReferralRepo) GetLatestUnconvertedByReferredTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerReferral, error) {
	return nil, nil
}

func (m *mockTrainerServiceReferralRepo) MarkConverted(_ context.Context, _ uuid.UUID, _ string, _ time.Time) error {
	return nil
}

func (m *mockTrainerServiceReferralRepo) MarkExpired(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *mockTrainerServiceReferralRepo) ExpireOverdueByAffiliateTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	return 0, nil
}

func (m *mockTrainerServiceReferralRepo) GetByAffiliateTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int) ([]repositories.ReferralHistoryItem, int64, error) {
	return nil, 0, nil
}

func (m *mockTrainerServiceReferralRepo) GetSummaryByAffiliateTrainerID(_ context.Context, _ uuid.UUID) (repositories.ReferralSummary, error) {
	return repositories.ReferralSummary{}, nil
}

type mockTrainerNotificationService struct{}

func (m *mockTrainerNotificationService) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}

func (m *mockTrainerNotificationService) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (m *mockTrainerNotificationService) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockTrainerNotificationService) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (m *mockTrainerNotificationService) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockTrainerNotificationService) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

func (m *mockTrainerServiceEmailSender) SendResetPassword(_ context.Context, _, _ string) error {
	return nil
}

func (m *mockTrainerServiceEmailSender) SendRegisterEmail(_ context.Context, _, _, _ string) error {
	m.sendRegisterCalled = true
	return m.sendRegisterErr
}

type uniqueViolationError struct{}

func (e *uniqueViolationError) Error() string {
	return "unique constraint violation"
}

// --- Test Helper Functions ---

func newTestTrainerForTrainerService(t *testing.T) *entities.Trainer {
	t.Helper()
	trainer, err := entities.NewTrainer("Jane", "Smith", "female", "15-05-1985")
	require.NoError(t, err)
	return trainer
}

func makeTrainerList(count int) []entities.Trainer {
	trainers := make([]entities.Trainer, count)
	for i := 0; i < count; i++ {
		trainer, _ := entities.NewTrainer("Trainer", string(rune('A'+i)), "male", "01-01-1990")
		trainer.Id = uuid.New()
		trainers[i] = *trainer
	}
	return trainers
}

// --- Tests for TrainerService.RegisterTrainer ---

func TestTrainerService_RegisterTrainer_ValidInput_Succeeds(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	accountRepo := &mockTrainerServiceAccountRepo{trainerRepo: trainerRepo}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	result, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.NoError(t, err)
	assert.True(t, trainerRepo.createCalled)
	assert.True(t, accountRepo.createCalled)
	assert.True(t, emailSender.sendRegisterCalled)
	// #355: the new trainer is logged in straight away, email not yet confirmed.
	require.NotNil(t, result)
	assert.NotEmpty(t, result.AuthToken)
	assert.Equal(t, entities.TrainerAccount, result.AccountType)
	assert.False(t, result.EmailConfirmed)
}

func TestTrainerService_RegisterTrainer_WithValidReferral_CreatesReferral(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	referralRepo := &mockTrainerServiceReferralRepo{}
	affiliate := entities.NewTrainerAffiliate(uuid.New(), uuid.New(), "AFF12345")
	accountRepo := &mockTrainerServiceAccountRepo{
		trainerRepo:   trainerRepo,
		affiliateRepo: &mockTrainerServiceAffiliateRepo{affiliate: affiliate},
		referralRepo:  referralRepo,
		accountByID: &entities.Account{
			Id:    affiliate.AccountID,
			Email: "affiliate@example.com",
		},
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainerWithReferrals(
		trainerRepo,
		accountRepo,
		accountRepo.affiliateRepo,
		referralRepo,
		nil,
		nil,
		currentSvc,
		&mockTrainerNotificationService{},
		emailSender,
		&testLogger{},
	)

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
		ReferralCode:      "aff12345",
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.NoError(t, err)
	assert.True(t, referralRepo.createCalled)
}

func TestTrainerService_RegisterTrainer_InvalidReferralCode_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	accountRepo := &mockTrainerServiceAccountRepo{
		trainerRepo:   trainerRepo,
		affiliateRepo: &mockTrainerServiceAffiliateRepo{},
		referralRepo:  &mockTrainerServiceReferralRepo{},
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainerWithReferrals(
		trainerRepo,
		accountRepo,
		accountRepo.affiliateRepo,
		accountRepo.referralRepo,
		nil,
		nil,
		currentSvc,
		&mockTrainerNotificationService{},
		emailSender,
		&testLogger{},
	)

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
		ReferralCode:      "missing",
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "invalid_referral_code", appErr.Message)
}

func TestTrainerService_RegisterTrainer_InactiveReferralCode_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	affiliate := entities.NewTrainerAffiliate(uuid.New(), uuid.New(), "AFF12345")
	affiliate.IsActive = false
	accountRepo := &mockTrainerServiceAccountRepo{
		trainerRepo:   trainerRepo,
		affiliateRepo: &mockTrainerServiceAffiliateRepo{affiliate: affiliate},
		referralRepo:  &mockTrainerServiceReferralRepo{},
		accountByID: &entities.Account{
			Id:    affiliate.AccountID,
			Email: "affiliate@example.com",
		},
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainerWithReferrals(
		trainerRepo,
		accountRepo,
		accountRepo.affiliateRepo,
		accountRepo.referralRepo,
		nil,
		nil,
		currentSvc,
		&mockTrainerNotificationService{},
		emailSender,
		&testLogger{},
	)

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
		ReferralCode:      "AFF12345",
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "inactive_referral_code", appErr.Message)
}

func TestTrainerService_RegisterTrainer_SelfReferral_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	affiliate := entities.NewTrainerAffiliate(uuid.New(), uuid.New(), "AFF12345")
	accountRepo := &mockTrainerServiceAccountRepo{
		trainerRepo:   trainerRepo,
		affiliateRepo: &mockTrainerServiceAffiliateRepo{affiliate: affiliate},
		referralRepo:  &mockTrainerServiceReferralRepo{},
		accountByID: &entities.Account{
			Id:    affiliate.AccountID,
			Email: "self@example.com",
		},
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainerWithReferrals(
		trainerRepo,
		accountRepo,
		accountRepo.affiliateRepo,
		accountRepo.referralRepo,
		nil,
		nil,
		currentSvc,
		&mockTrainerNotificationService{},
		emailSender,
		&testLogger{},
	)

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "self@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
		ReferralCode:      "AFF12345",
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "self_referral_not_allowed", appErr.Message)
}

func TestTrainerService_RegisterTrainer_ReferralCreateFails_ReturnsError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	referralRepo := &mockTrainerServiceReferralRepo{createErr: errors.New("insert failed")}
	affiliate := entities.NewTrainerAffiliate(uuid.New(), uuid.New(), "AFF12345")
	accountRepo := &mockTrainerServiceAccountRepo{
		trainerRepo:   trainerRepo,
		affiliateRepo: &mockTrainerServiceAffiliateRepo{affiliate: affiliate},
		referralRepo:  referralRepo,
		accountByID: &entities.Account{
			Id:    affiliate.AccountID,
			Email: "affiliate@example.com",
		},
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainerWithReferrals(
		trainerRepo,
		accountRepo,
		accountRepo.affiliateRepo,
		referralRepo,
		nil,
		nil,
		currentSvc,
		&mockTrainerNotificationService{},
		emailSender,
		&testLogger{},
	)

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
		ReferralCode:      "AFF12345",
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	require.Error(t, err)
	assert.True(t, referralRepo.createCalled)
}

func TestTrainerService_RegisterTrainer_NoCountry_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
}

func TestTrainerService_RegisterTrainer_NonHRCountry_Succeeds(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	accountRepo := &mockTrainerServiceAccountRepo{trainerRepo: trainerRepo}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "US",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.NoError(t, err)
	assert.True(t, trainerRepo.createCalled)
	assert.True(t, accountRepo.createCalled)
	assert.True(t, emailSender.sendRegisterCalled)
}

func TestTrainerService_RegisterTrainer_NormalizesEmailBeforePersisting(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	accountRepo := &mockTrainerServiceAccountRepo{trainerRepo: trainerRepo}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             " Jane@Example.com ",
		Password:          "StrongPass123!",
		Country:           "US",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, accountRepo.createdAccount)
	assert.Equal(t, "jane@example.com", string(accountRepo.createdAccount.Email))
}

func TestTrainerService_RegisterTrainer_InvalidEmail_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "invalid-email",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.Error(t, err)
}

func TestTrainerService_RegisterTrainer_Underage_ReturnsTranslatedValidationError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "01-01-2012",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
	assert.Equal(t, "user_age_validation_older_than", appErr.Message)
	assert.Equal(t, "user_age_validation_older_than", appErr.Fields["date_of_birth"])
	assert.False(t, trainerRepo.createCalled)
	assert.False(t, accountRepo.createCalled)
}

func TestTrainerService_RegisterTrainer_DuplicateEmail_ReturnsConflictError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	accountRepo := &mockTrainerServiceAccountRepo{
		uniqueViolation: true,
		trainerRepo:     trainerRepo,
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrDuplicateEmail, appErr.Code)
}

func TestTrainerService_RegisterTrainer_TransactionFails_PropagatesError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	accountRepo := &mockTrainerServiceAccountRepo{
		transactionErr: errors.New("transaction failed"),
		trainerRepo:    trainerRepo,
	}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterTrainerCommand{
		FirstName:         "Jane",
		LastName:          "Smith",
		Sex:               "female",
		DateOfBirth:       "15-05-1985",
		Email:             "jane@example.com",
		Password:          "StrongPass123!",
		Country:           "HR",
		TermsAccepted:     true,
		PrivacyAccepted:   true,
		HealthDataConsent: true,
	}

	_, err := svc.RegisterTrainer(context.Background(), cmd)

	assert.Error(t, err)
}

// --- Tests for TrainerService.GetPaginated ---

func TestTrainerService_GetPaginated_ReturnsTrainers(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainers := makeTrainerList(5)
	trainerRepo := &mockTrainerServiceTrainerRepo{
		trainers:   trainers,
		totalCount: 5,
	}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	result, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Items, 5)
	assert.Equal(t, int64(5), result.TotalItems)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.PageSize)
}

func TestTrainerService_GetPaginated_WithSearch_ReturnsFilteredTrainers(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainers := makeTrainerList(5)
	trainerRepo := &mockTrainerServiceTrainerRepo{
		trainers:   trainers,
		totalCount: 5,
	}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	result, err := svc.GetPaginated(context.Background(), 1, 10, "search", "en")

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestTrainerService_GetPaginated_WithInternalAccess_IncludesInternalTrainers(t *testing.T) {
	accountID := uuid.New()
	currentSvc := &mockTrainerServiceCurrentUserService{
		user: &shared.CurrentUser{Id: accountID, CanViewInternalTrainers: true},
	}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainerRepo := &mockTrainerServiceTrainerRepo{
		trainers:   []entities.Trainer{},
		totalCount: 0,
	}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	_, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	require.NoError(t, err)
	assert.True(t, trainerRepo.includeInternal)
}

func TestTrainerService_GetPaginated_WithoutInternalAccess_ExcludesInternalTrainers(t *testing.T) {
	accountID := uuid.New()
	currentSvc := &mockTrainerServiceCurrentUserService{
		user: &shared.CurrentUser{Id: accountID, CanViewInternalTrainers: false},
	}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainerRepo := &mockTrainerServiceTrainerRepo{
		trainers:   []entities.Trainer{},
		totalCount: 0,
	}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	_, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	require.NoError(t, err)
	assert.False(t, trainerRepo.includeInternal)
}

func TestTrainerService_GetPaginated_NoAuth_ExcludesInternalTrainers(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainerRepo := &mockTrainerServiceTrainerRepo{
		trainers:   []entities.Trainer{},
		totalCount: 0,
	}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	_, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	require.NoError(t, err)
	assert.False(t, trainerRepo.includeInternal)
}

func TestTrainerService_GetPaginated_OnlyReturnsApprovedTrainers(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	_, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	require.NoError(t, err)
	assert.Equal(t, "verified", trainerRepo.verificationStatus)
}

// --- Tests for TrainerService.GetCurrentTrainer ---

func TestTrainerService_GetCurrentTrainer_ReturnsTrainer(t *testing.T) {
	trainer := newTestTrainerForTrainerService(t)

	currentSvc := &mockTrainerServiceCurrentUserService{
		getTrainer: trainer,
	}

	accountRepo := &mockTrainerServiceAccountRepo{}
	trainerRepo := &mockTrainerServiceTrainerRepo{trainer: trainer}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	result, err := svc.GetCurrentTrainer(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, trainer.Id, result.Id)
}

func TestTrainerService_GetCurrentTrainer_CurrentUserFails_PropagatesError(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{
		getTrainerErr: apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer not found"),
	}

	accountRepo := &mockTrainerServiceAccountRepo{}
	trainerRepo := &mockTrainerServiceTrainerRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	svc := NewTrainer(trainerRepo, accountRepo, currentSvc, emailSender, &testLogger{})

	result, err := svc.GetCurrentTrainer(context.Background())

	assert.Nil(t, result)
	assert.Error(t, err)
}

// --- Stubs + tests for portfolio preview enrichment on GetPaginated ---

type mockTrainerServiceProfileRepo struct {
	published    map[uuid.UUID]*entities.TrainerProfile
	publishedErr error
	requestedIds []uuid.UUID
}

func (m *mockTrainerServiceProfileRepo) Create(_ context.Context, _ *entities.TrainerProfile) error {
	return nil
}
func (m *mockTrainerServiceProfileRepo) Update(_ context.Context, _ *entities.TrainerProfile) error {
	return nil
}
func (m *mockTrainerServiceProfileRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.TrainerProfile, error) {
	return nil, nil
}
func (m *mockTrainerServiceProfileRepo) GetBySlug(_ context.Context, _ string) (*entities.TrainerProfile, error) {
	return nil, nil
}
func (m *mockTrainerServiceProfileRepo) GetPublishedByTrainerIds(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	m.requestedIds = ids
	if m.publishedErr != nil {
		return nil, m.publishedErr
	}
	if m.published == nil {
		return map[uuid.UUID]*entities.TrainerProfile{}, nil
	}
	return m.published, nil
}
func (m *mockTrainerServiceProfileRepo) GetByTrainerIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	return map[uuid.UUID]*entities.TrainerProfile{}, nil
}
func (m *mockTrainerServiceProfileRepo) SlugExists(_ context.Context, _ string, _ *uuid.UUID) (bool, error) {
	return false, nil
}
func (m *mockTrainerServiceProfileRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (m *mockTrainerServiceProfileRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.TrainerProfile, error) {
	return nil, nil
}

type mockTrainerServiceTagAssignRepo struct {
	tags         map[uuid.UUID][]entities.TrainerTag
	tagsErr      error
	requestedIds []uuid.UUID
}

func (m *mockTrainerServiceTagAssignRepo) ReplaceAll(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
	return nil
}
func (m *mockTrainerServiceTagAssignRepo) GetTagsByTrainerId(_ context.Context, _ uuid.UUID) ([]entities.TrainerTag, error) {
	return nil, nil
}
func (m *mockTrainerServiceTagAssignRepo) GetTagsByTrainerIds(_ context.Context, ids []uuid.UUID) (map[uuid.UUID][]entities.TrainerTag, error) {
	m.requestedIds = ids
	if m.tagsErr != nil {
		return nil, m.tagsErr
	}
	if m.tags == nil {
		return map[uuid.UUID][]entities.TrainerTag{}, nil
	}
	return m.tags, nil
}
func (m *mockTrainerServiceTagAssignRepo) CountByTrainerId(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

func TestTrainerService_GetPaginated_AttachesPortfolioPreviewForPublishedTrainers(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainers := makeTrainerList(2)
	publishedID := trainers[0].Id
	unpublishedID := trainers[1].Id

	profileRepo := &mockTrainerServiceProfileRepo{
		published: map[uuid.UUID]*entities.TrainerProfile{
			publishedID: {
				TrainerId:       publishedID,
				Slug:            "jane-doe-trainer",
				IsPublished:     true,
				IsVerified:      true,
				IsFeatured:      true,
				Headline:        "Strength coach",
				PricePerSession: 5000,
				PricePerMonth:   50000,
				PriceCurrency:   "EUR",
			},
		},
	}
	tagAssignRepo := &mockTrainerServiceTagAssignRepo{
		tags: map[uuid.UUID][]entities.TrainerTag{
			publishedID: {{Id: uuid.New(), Slug: "powerlifting", NameEn: "Powerlifting", NameHr: "Dizanje utega"}},
		},
	}

	trainerRepo := &mockTrainerServiceTrainerRepo{trainers: trainers, totalCount: 2}

	svc := NewTrainerWithReferrals(trainerRepo, accountRepo, nil, nil, profileRepo, tagAssignRepo, currentSvc, nil, emailSender, &testLogger{})

	result, err := svc.GetPaginated(context.Background(), 1, 10, "", "hr")
	require.NoError(t, err)
	require.Len(t, result.Items, 2)

	for i := range result.Items {
		item := result.Items[i]
		switch item.Id {
		case publishedID:
			require.NotNil(t, item.PortfolioPreview, "published trainer should have a preview")
			assert.Equal(t, "jane-doe-trainer", item.PortfolioPreview.Slug)
			assert.True(t, item.PortfolioPreview.IsPublished)
			assert.Equal(t, "Strength coach", item.PortfolioPreview.Headline)
			require.Len(t, item.PortfolioPreview.Tags, 1)
			// Tag name is localized per Accept-Language ("hr").
			assert.Equal(t, "Dizanje utega", item.PortfolioPreview.Tags[0].Name)
			assert.Equal(t, 5000, item.PortfolioPreview.PricePerSession)
			assert.Equal(t, "EUR", item.PortfolioPreview.PriceCurrency)
			// Flat badges mirror the preview so clients can read them at the top level.
			assert.True(t, item.IsVerified)
			assert.True(t, item.IsFeatured)
		case unpublishedID:
			assert.Nil(t, item.PortfolioPreview, "trainer without a published profile should have no preview")
			assert.False(t, item.IsVerified)
			assert.False(t, item.IsFeatured)
		}
	}

	// Profiles are batch-loaded for every trainer on the page (no N+1).
	assert.ElementsMatch(t, []uuid.UUID{publishedID, unpublishedID}, profileRepo.requestedIds)
	// Tags are only loaded for the trainers that actually have a published profile.
	assert.ElementsMatch(t, []uuid.UUID{publishedID}, tagAssignRepo.requestedIds)
}

func TestTrainerService_GetPaginated_ProfileRepoError_ReturnsListWithoutPreviews(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainers := makeTrainerList(2)
	profileRepo := &mockTrainerServiceProfileRepo{publishedErr: errors.New("db down")}
	tagAssignRepo := &mockTrainerServiceTagAssignRepo{}
	trainerRepo := &mockTrainerServiceTrainerRepo{trainers: trainers, totalCount: 2}

	svc := NewTrainerWithReferrals(trainerRepo, accountRepo, nil, nil, profileRepo, tagAssignRepo, currentSvc, nil, emailSender, &testLogger{})

	result, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	require.NoError(t, err)
	require.Len(t, result.Items, 2)
	for i := range result.Items {
		assert.Nil(t, result.Items[i].PortfolioPreview)
	}
}

func TestTrainerService_GetPaginated_TagRepoError_AttachesPreviewWithoutTags(t *testing.T) {
	currentSvc := &mockTrainerServiceCurrentUserService{}
	accountRepo := &mockTrainerServiceAccountRepo{}
	emailSender := &mockTrainerServiceEmailSender{}

	trainers := makeTrainerList(1)
	publishedID := trainers[0].Id

	profileRepo := &mockTrainerServiceProfileRepo{
		published: map[uuid.UUID]*entities.TrainerProfile{
			publishedID: {TrainerId: publishedID, Slug: "jane-doe-trainer", IsPublished: true, Headline: "Strength coach"},
		},
	}
	// Tags fail to load — preview should still be attached, just without tags.
	tagAssignRepo := &mockTrainerServiceTagAssignRepo{tagsErr: errors.New("tag db down")}
	trainerRepo := &mockTrainerServiceTrainerRepo{trainers: trainers, totalCount: 1}

	svc := NewTrainerWithReferrals(trainerRepo, accountRepo, nil, nil, profileRepo, tagAssignRepo, currentSvc, nil, emailSender, &testLogger{})

	result, err := svc.GetPaginated(context.Background(), 1, 10, "", "en")

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	preview := result.Items[0].PortfolioPreview
	require.NotNil(t, preview, "preview should still be attached when tag loading fails")
	assert.Equal(t, "jane-doe-trainer", preview.Slug)
	assert.Empty(t, preview.Tags, "tags should be empty when the tag repo errors")
}

func (m *mockTrainerNotificationService) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *mockTrainerNotificationService) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
