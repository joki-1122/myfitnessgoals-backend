package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

// --- Test Stubs ---

type mockCurrentUserServiceAccountRepo struct {
	account       *entities.Account
	err           error
	getByIDCalled bool
}

func (m *mockCurrentUserServiceAccountRepo) Create(_ context.Context, _ *entities.Account) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceAccountRepo) Update(_ context.Context, _ *entities.Account) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	m.getByIDCalled = true
	if m.err != nil {
		return nil, m.err
	}
	return m.account, nil
}

func (m *mockCurrentUserServiceAccountRepo) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceAccountRepo) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceAccountRepo) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceAccountRepo) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceAccountRepo) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockCurrentUserServiceAccountRepo) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockCurrentUserServiceAccountRepo) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockCurrentUserServiceAccountRepo) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type mockCurrentUserServiceTrainerRepo struct {
	trainer *entities.Trainer
	err     error
}

func (m *mockCurrentUserServiceTrainerRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceTrainerRepo) Create(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (m *mockCurrentUserServiceTrainerRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (m *mockCurrentUserServiceTrainerRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	return m.trainer, m.err
}

func (m *mockCurrentUserServiceTrainerRepo) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}

func (m *mockCurrentUserServiceTrainerRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockCurrentUserServiceTrainerRepo) Update(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (m *mockCurrentUserServiceTrainerRepo) CountTotal(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockCurrentUserServiceTrainerRepo) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (m *mockCurrentUserServiceTrainerRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (m *mockCurrentUserServiceTrainerRepo) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (m *mockCurrentUserServiceTrainerRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type mockCurrentUserServiceClientRepo struct {
	client *entities.Client
	err    error
}

func (m *mockCurrentUserServiceClientRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceClientRepo) Create(_ context.Context, _ *entities.Client) error {
	return nil
}

func (m *mockCurrentUserServiceClientRepo) GetClientById(_ context.Context, _ uuid.UUID) (*entities.Client, error) {
	return m.client, m.err
}

func (m *mockCurrentUserServiceClientRepo) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}

func (m *mockCurrentUserServiceClientRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockCurrentUserServiceClientRepo) Update(_ context.Context, _ *entities.Client) error {
	return nil
}

func (m *mockCurrentUserServiceClientRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (m *mockCurrentUserServiceClientRepo) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (m *mockCurrentUserServiceClientRepo) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

// --- Test Helper Functions ---

func generateValidAuthToken(t *testing.T, accountID uuid.UUID, email, accountType string, canViewInternalTrainers ...bool) string {
	t.Helper()
	token, _, err := utils.GenerateAuthTokenPairs(accountID, email, accountType, false, canViewInternalTrainers...)
	require.NoError(t, err)
	return token
}

// --- Tests for CurrentUserService.Get ---

func TestCurrentUserService_Get_ReturnsCurrentUser(t *testing.T) {
	accountID := uuid.New()
	email := "test@example.com"
	t.Cleanup(func() {
		internalTrainerAccessOverrides.Delete(accountID)
	})

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, accountID, email, entities.TrainerAccount, true)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	user, err := svc.Get(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, accountID, user.Id)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, entities.TrainerAccount, user.Type)
	assert.False(t, user.HasFreeAccess)
	assert.True(t, user.CanViewInternalTrainers)
	assert.False(t, accountRepo.getByIDCalled)
}

func TestCurrentUserService_Get_UsesInternalTrainerAccessOverride(t *testing.T) {
	accountID := uuid.New()
	email := "test@example.com"
	t.Cleanup(func() {
		internalTrainerAccessOverrides.Delete(accountID)
	})

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, accountID, email, entities.TrainerAccount, false)
	ctx := contextutils.SetAuthToken(context.Background(), token)
	setInternalTrainerAccessOverride(accountID, true)

	user, err := svc.Get(ctx)

	require.NoError(t, err)
	require.NotNil(t, user)
	assert.True(t, user.CanViewInternalTrainers)
}

func TestCurrentUserService_Get_LoadsInternalTrainerAccessForStaleToken(t *testing.T) {
	accountID := uuid.New()
	email := "test@example.com"
	t.Cleanup(func() {
		internalTrainerAccessOverrides.Delete(accountID)
	})

	accountRepo := &mockCurrentUserServiceAccountRepo{
		account: &entities.Account{Id: accountID, CanViewInternalTrainers: true},
	}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, accountID, email, entities.TrainerAccount, false)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	user, err := svc.Get(ctx)

	require.NoError(t, err)
	require.NotNil(t, user)
	assert.True(t, user.CanViewInternalTrainers)
	assert.True(t, accountRepo.getByIDCalled)
}

func TestCurrentUserService_Get_NoAuthToken_ReturnsUnauthorizedError(t *testing.T) {
	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	ctx := context.Background()

	user, err := svc.Get(ctx)

	assert.Nil(t, user)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTokenInvalid, appErr.Code)
}

func TestCurrentUserService_Get_InvalidToken_ReturnsUnauthorizedError(t *testing.T) {
	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	// Set an invalid token in context
	ctx := contextutils.SetAuthToken(context.Background(), "invalid-token")

	user, err := svc.Get(ctx)

	assert.Nil(t, user)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTokenInvalid, appErr.Code)
}

// --- Tests for CurrentUserService.GetCurrentTrainer ---

func TestCurrentUserService_GetCurrentTrainer_ReturnsTrainer(t *testing.T) {
	trainerID := uuid.New()

	trainer := &entities.Trainer{
		Id: trainerID,
	}

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{trainer: trainer}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, trainerID, "trainer@example.com", entities.TrainerAccount)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	result, err := svc.GetCurrentTrainer(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, trainerID, result.Id)
}

func TestCurrentUserService_GetCurrentTrainer_NoAuthToken_ReturnsUnauthorizedError(t *testing.T) {
	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	ctx := context.Background()

	result, err := svc.GetCurrentTrainer(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTokenInvalid, appErr.Code)
	assert.Equal(t, 401, appErr.HTTPStatus)
}

func TestCurrentUserService_GetCurrentTrainer_InvalidToken_ReturnsError(t *testing.T) {
	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	ctx := contextutils.SetAuthToken(context.Background(), "invalid-token")

	result, err := svc.GetCurrentTrainer(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)
}

func TestCurrentUserService_GetCurrentTrainer_ClientAccount_ReturnsForbiddenError(t *testing.T) {
	clientID := uuid.New()

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, clientID, "client@example.com", entities.ClientAccount)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	result, err := svc.GetCurrentTrainer(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTrainerOnlyAction, appErr.Code)
	assert.Equal(t, 403, appErr.HTTPStatus)
}

func TestCurrentUserService_GetCurrentTrainer_TrainerNotFound_ReturnsRepositoryError(t *testing.T) {
	trainerID := uuid.New()

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{err: apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer not found")}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, trainerID, "trainer@example.com", entities.TrainerAccount)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	result, err := svc.GetCurrentTrainer(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTrainerNotFound, appErr.Code)
}

// --- Tests for CurrentUserService.GetCurrentClient ---

func TestCurrentUserService_GetCurrentClient_ReturnsClient(t *testing.T) {
	clientID := uuid.New()

	client := &entities.Client{
		Id: clientID,
	}

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{client: client}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, clientID, "client@example.com", entities.ClientAccount)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	result, err := svc.GetCurrentClient(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, clientID, result.Id)
}

func TestCurrentUserService_GetCurrentClient_NoAuthToken_ReturnsUnauthorizedError(t *testing.T) {
	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	ctx := context.Background()

	result, err := svc.GetCurrentClient(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTokenInvalid, appErr.Code)
	assert.Equal(t, 401, appErr.HTTPStatus)
}

func TestCurrentUserService_GetCurrentClient_TrainerAccount_ReturnsForbiddenError(t *testing.T) {
	trainerID := uuid.New()

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, trainerID, "trainer@example.com", entities.TrainerAccount)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	result, err := svc.GetCurrentClient(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
	assert.Equal(t, 403, appErr.HTTPStatus)
}

func TestCurrentUserService_GetCurrentClient_ClientNotFound_ReturnsRepositoryError(t *testing.T) {
	clientID := uuid.New()

	accountRepo := &mockCurrentUserServiceAccountRepo{}
	trainerRepo := &mockCurrentUserServiceTrainerRepo{}
	clientRepo := &mockCurrentUserServiceClientRepo{err: apperrors.NewNotFoundError(apperrors.ErrClientNotFound, "client not found")}

	svc := NewCurrentUser(accountRepo, trainerRepo, clientRepo)

	token := generateValidAuthToken(t, clientID, "client@example.com", entities.ClientAccount)
	ctx := contextutils.SetAuthToken(context.Background(), token)

	result, err := svc.GetCurrentClient(ctx)

	assert.Nil(t, result)
	assert.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrClientNotFound, appErr.Code)
}
