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

type stubCurrentUserServiceForUser struct {
	user          *shared.CurrentUser
	getErr        error
	getClient     *entities.Client
	getClientErr  error
	getTrainer    *entities.Trainer
	getTrainerErr error
}

func (s *stubCurrentUserServiceForUser) Get(_ context.Context) (*shared.CurrentUser, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.user, nil
}

func (s *stubCurrentUserServiceForUser) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return s.getTrainer, s.getTrainerErr
}

func (s *stubCurrentUserServiceForUser) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return s.getClient, s.getClientErr
}

type mockUserServiceAccountRepo struct {
	account     *entities.Account
	getByIdErr  error
	updateErr   error
	updatedAcct *entities.Account
}

func (m *mockUserServiceAccountRepo) Create(_ context.Context, _ *entities.Account) error {
	return nil
}

func (m *mockUserServiceAccountRepo) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return nil, nil
}

func (m *mockUserServiceAccountRepo) Update(ctx context.Context, acc *entities.Account) error {
	m.updatedAcct = acc
	return m.updateErr
}

func (m *mockUserServiceAccountRepo) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *mockUserServiceAccountRepo) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return m.account, m.getByIdErr
}

func (m *mockUserServiceAccountRepo) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (m *mockUserServiceAccountRepo) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (m *mockUserServiceAccountRepo) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockUserServiceAccountRepo) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockUserServiceAccountRepo) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockUserServiceAccountRepo) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (m *mockUserServiceAccountRepo) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (m *mockUserServiceAccountRepo) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (m *mockUserServiceAccountRepo) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (m *mockUserServiceAccountRepo) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (m *mockUserServiceAccountRepo) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockUserServiceAccountRepo) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockUserServiceAccountRepo) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockUserServiceAccountRepo) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type mockUserServiceTrainerRepo struct {
	trainer   *entities.Trainer
	updateErr error
	updatedTr *entities.Trainer
}

func (m *mockUserServiceTrainerRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (m *mockUserServiceTrainerRepo) Create(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (m *mockUserServiceTrainerRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (m *mockUserServiceTrainerRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	return m.trainer, nil
}

func (m *mockUserServiceTrainerRepo) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}

func (m *mockUserServiceTrainerRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockUserServiceTrainerRepo) Update(ctx context.Context, tr *entities.Trainer) error {
	m.updatedTr = tr
	return m.updateErr
}

func (m *mockUserServiceTrainerRepo) CountTotal(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockUserServiceTrainerRepo) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (m *mockUserServiceTrainerRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (m *mockUserServiceTrainerRepo) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (m *mockUserServiceTrainerRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type mockUserServiceClientRepo struct {
	client    *entities.Client
	updateErr error
	updatedCl *entities.Client
}

func (m *mockUserServiceClientRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}

func (m *mockUserServiceClientRepo) Create(_ context.Context, _ *entities.Client) error {
	return nil
}

func (m *mockUserServiceClientRepo) GetClientById(_ context.Context, _ uuid.UUID) (*entities.Client, error) {
	return m.client, nil
}

func (m *mockUserServiceClientRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockUserServiceClientRepo) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}

func (m *mockUserServiceClientRepo) Update(ctx context.Context, cl *entities.Client) error {
	m.updatedCl = cl
	return m.updateErr
}

func (m *mockUserServiceClientRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (m *mockUserServiceClientRepo) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (m *mockUserServiceClientRepo) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

type userServiceNotificationStub struct {
	silentCalls []userServiceSilentSyncCall
	silentErr   error
}

type userServiceSilentSyncCall struct {
	accountIds  uuid.UUIDs
	syncTargets []string
}

func (n *userServiceNotificationStub) SilentSync(_ context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	n.silentCalls = append(n.silentCalls, userServiceSilentSyncCall{
		accountIds:  accountIds,
		syncTargets: syncTargets,
	})
	return n.silentErr
}

func (n *userServiceNotificationStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *userServiceNotificationStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *userServiceNotificationStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *userServiceNotificationStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *userServiceNotificationStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

// --- Test Helper Functions ---

func newTestAccount(t *testing.T, email, password, accountType string) *entities.Account {
	t.Helper()
	acc, err := entities.NewAccount(email, password, accountType, "US", uuid.New(), true, true)
	require.NoError(t, err)
	return acc
}

func newTestClient(t *testing.T) *entities.Client {
	t.Helper()
	client, err := entities.NewClient("John", "Doe", "male", 80000, 1800, "01-01-1990")
	require.NoError(t, err)
	return client
}

func newTestTrainer(t *testing.T) *entities.Trainer {
	t.Helper()
	trainer, err := entities.NewTrainer("Jane", "Smith", "female", "15-05-1985")
	require.NoError(t, err)
	return trainer
}

// --- Tests for UserService.UpdatePassword ---

func TestUserService_UpdatePassword_ValidOldPassword_Succeeds(t *testing.T) {
	accID := uuid.New()
	email := "user@example.com"
	account := newTestAccount(t, email, fakePw("Old"), entities.ClientAccount)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	cmd := &commands.UpdatePasswordCommand{
		OldPassword: fakePw("Old"),
		NewPassword: fakePw("New"),
	}

	err := svc.UpdatePassword(context.Background(), cmd)

	assert.NoError(t, err)
	assert.NotNil(t, accountRepo.updatedAcct)
}

func TestUserService_UpdatePassword_InvalidOldPassword_Fails(t *testing.T) {
	accID := uuid.New()
	email := "user@example.com"
	account := newTestAccount(t, email, fakePw("Old"), entities.ClientAccount)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	cmd := &commands.UpdatePasswordCommand{
		OldPassword: fakePw("Wrong"),
		NewPassword: fakePw("New"),
	}

	err := svc.UpdatePassword(context.Background(), cmd)

	assert.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrInvalidCredentials, appErr.Code)
}

func TestUserService_UpdatePassword_GetCurrentUserFails_PropagatesError(t *testing.T) {
	currentSvc := &stubCurrentUserServiceForUser{
		getErr: apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "user not found"),
	}

	accountRepo := &mockUserServiceAccountRepo{}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	cmd := &commands.UpdatePasswordCommand{
		OldPassword: fakePw("Old"),
		NewPassword: fakePw("New"),
	}

	err := svc.UpdatePassword(context.Background(), cmd)

	assert.Error(t, err)
}

func TestUserService_UpdatePassword_AccountNotFound_Fails(t *testing.T) {
	accID := uuid.New()
	email := "user@example.com"

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{
		getByIdErr: apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "account not found"),
	}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	cmd := &commands.UpdatePasswordCommand{
		OldPassword: fakePw("Old"),
		NewPassword: fakePw("New"),
	}

	err := svc.UpdatePassword(context.Background(), cmd)

	assert.Error(t, err)
}

func TestUserService_UpdatePassword_UpdateAccountFails_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "user@example.com"
	account := newTestAccount(t, email, fakePw("Old"), entities.ClientAccount)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{
		account:   account,
		updateErr: errors.New("database error"),
	}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	cmd := &commands.UpdatePasswordCommand{
		OldPassword: fakePw("Old"),
		NewPassword: fakePw("New"),
	}

	err := svc.UpdatePassword(context.Background(), cmd)

	assert.Error(t, err)
}

// --- Tests for UserService.UpdateProfile ---

func TestUserService_UpdateProfile_Client_Succeeds(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	account.GrantHealthDataConsent(entities.CurrentHealthDataConsentVersion)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          "client",
			Email:         email,
			HasFreeAccess: false,
		},
		getClient:    client,
		getClientErr: nil,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	firstName := "Jane"
	lastName := "Smith"
	dateOfBirth := "01-01-1990"

	cmd := &commands.UpdateProfileCommand{
		FirstName:   firstName,
		LastName:    lastName,
		DateOfBirth: dateOfBirth,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	assert.NoError(t, err)
	assert.NotNil(t, clientRepo.updatedCl)
}

func TestUserService_UpdateProfile_Trainer_Succeeds(t *testing.T) {
	accID := uuid.New()
	email := "trainer@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.TrainerAccount)
	trainer := newTestTrainer(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          "trainer",
			Email:         email,
			HasFreeAccess: false,
		},
		getTrainer:    trainer,
		getTrainerErr: nil,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	firstName := "John"
	lastName := "Doe"
	dateOfBirth := "15-01-1985"

	cmd := &commands.UpdateProfileCommand{
		FirstName:   firstName,
		LastName:    lastName,
		DateOfBirth: dateOfBirth,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	assert.NoError(t, err)
	assert.NotNil(t, trainerRepo.updatedTr)
}

func TestUserService_UpdateProfile_GetCurrentUserFails_PropagatesError(t *testing.T) {
	currentSvc := &stubCurrentUserServiceForUser{
		getErr: apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "user not found"),
	}

	accountRepo := &mockUserServiceAccountRepo{}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	firstName := "John"
	cmd := &commands.UpdateProfileCommand{
		FirstName: firstName,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	assert.Error(t, err)
}

func TestUserService_UpdateProfile_ClientUpdateFails_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	account.GrantHealthDataConsent(entities.CurrentHealthDataConsentVersion)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          "client",
			Email:         email,
			HasFreeAccess: false,
		},
		getClient:    client,
		getClientErr: nil,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{
		updateErr: errors.New("database error"),
	}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	firstName := "Jane"
	cmd := &commands.UpdateProfileCommand{
		FirstName: firstName,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	assert.Error(t, err)
}

func TestUserService_UpdateProfile_GetCurrentClientFails_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          "client",
			Email:         email,
			HasFreeAccess: false,
		},
		getClientErr: apperrors.NewNotFoundError(apperrors.ErrClientNotFound, "client not found"),
	}

	accountRepo := &mockUserServiceAccountRepo{}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	firstName := "Jane"
	cmd := &commands.UpdateProfileCommand{
		FirstName: firstName,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	assert.Error(t, err)
}

func TestUserService_UpdateProfile_TrainerUpdateFails_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "trainer@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.TrainerAccount)
	trainer := newTestTrainer(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          "trainer",
			Email:         email,
			HasFreeAccess: false,
		},
		getTrainer:    trainer,
		getTrainerErr: nil,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{
		updateErr: errors.New("database error"),
	}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	firstName := "John"
	cmd := &commands.UpdateProfileCommand{
		FirstName: firstName,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	assert.Error(t, err)
}

func TestUserService_UpdateProfile_Client_SetsUnitSystem(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:      &shared.CurrentUser{Id: accID, Type: "client", Email: email},
		getClient: client,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}
	notifStub := &userServiceNotificationStub{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, notifStub, &testLogger{})

	imperial := entities.UnitSystemImperial
	cmd := &commands.UpdateProfileCommand{
		FirstName:   "Jane",
		LastName:    "Smith",
		DateOfBirth: "01-01-1990",
		UnitSystem:  &imperial,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, accountRepo.updatedAcct)
	assert.Equal(t, entities.UnitSystemImperial, accountRepo.updatedAcct.UnitSystem)
	require.Len(t, notifStub.silentCalls, 1, "SilentSync must be called once after unit_system write")
	assert.Equal(t, uuid.UUIDs{accID}, notifStub.silentCalls[0].accountIds)
	assert.Equal(t, []string{SyncClients}, notifStub.silentCalls[0].syncTargets)
}

func TestUserService_UpdateProfile_Trainer_SetsUnitSystem(t *testing.T) {
	accID := uuid.New()
	email := "trainer@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.TrainerAccount)
	trainer := newTestTrainer(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:       &shared.CurrentUser{Id: accID, Type: "trainer", Email: email},
		getTrainer: trainer,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}
	notifStub := &userServiceNotificationStub{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, notifStub, &testLogger{})

	imperial := entities.UnitSystemImperial
	cmd := &commands.UpdateProfileCommand{
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: "15-01-1985",
		UnitSystem:  &imperial,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, accountRepo.updatedAcct)
	assert.Equal(t, entities.UnitSystemImperial, accountRepo.updatedAcct.UnitSystem)
	require.Len(t, notifStub.silentCalls, 1, "SilentSync must be called once after unit_system write")
	assert.Equal(t, uuid.UUIDs{accID}, notifStub.silentCalls[0].accountIds)
	assert.Equal(t, []string{SyncTrainers}, notifStub.silentCalls[0].syncTargets)
}

func TestUserService_UpdateProfile_NilUnitSystem_LeavesAccountUntouched(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:      &shared.CurrentUser{Id: accID, Type: "client", Email: email},
		getClient: client,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}
	notifStub := &userServiceNotificationStub{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, notifStub, &testLogger{})

	cmd := &commands.UpdateProfileCommand{
		FirstName:   "Jane",
		LastName:    "Smith",
		DateOfBirth: "01-01-1990",
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.NoError(t, err)
	assert.Nil(t, accountRepo.updatedAcct, "account repo must not be updated when unit_system is nil")
	assert.Empty(t, notifStub.silentCalls, "SilentSync must not fire when unit_system is nil")
}

func TestUserService_UpdateProfile_InvalidUnitSystem_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:      &shared.CurrentUser{Id: accID, Type: "client", Email: email},
		getClient: client,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, &userServiceNotificationStub{}, &testLogger{})

	bogus := "furlongs"
	cmd := &commands.UpdateProfileCommand{
		FirstName:   "Jane",
		LastName:    "Smith",
		DateOfBirth: "01-01-1990",
		UnitSystem:  &bogus,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.Error(t, err)
	assert.Nil(t, accountRepo.updatedAcct, "account repo must not be updated when unit_system is invalid")
}

func TestUserService_UpdateProfile_GetAccountForUnitSystem_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:      &shared.CurrentUser{Id: accID, Type: "client", Email: email},
		getClient: client,
	}

	accountRepo := &mockUserServiceAccountRepo{
		getByIdErr: apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "account not found"),
	}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}
	notifStub := &userServiceNotificationStub{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, notifStub, &testLogger{})

	imperial := entities.UnitSystemImperial
	cmd := &commands.UpdateProfileCommand{
		FirstName:   "Jane",
		LastName:    "Smith",
		DateOfBirth: "01-01-1990",
		UnitSystem:  &imperial,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.Error(t, err)
	assert.Nil(t, accountRepo.updatedAcct, "account repo must not be updated when GetAccountById fails")
	assert.Empty(t, notifStub.silentCalls, "SilentSync must not fire when the write never happened")
}

func TestUserService_UpdateProfile_AccountUpdateForUnitSystem_PropagatesError(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:      &shared.CurrentUser{Id: accID, Type: "client", Email: email},
		getClient: client,
	}

	accountRepo := &mockUserServiceAccountRepo{
		account:   account,
		updateErr: errors.New("database error"),
	}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}
	notifStub := &userServiceNotificationStub{}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, notifStub, &testLogger{})

	imperial := entities.UnitSystemImperial
	cmd := &commands.UpdateProfileCommand{
		FirstName:   "Jane",
		LastName:    "Smith",
		DateOfBirth: "01-01-1990",
		UnitSystem:  &imperial,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.Error(t, err)
	assert.Empty(t, notifStub.silentCalls, "SilentSync must not fire when the account write fails")
}

func TestUserService_UpdateProfile_SilentSyncFailure_DoesNotFailRequest(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	client := newTestClient(t)

	currentSvc := &stubCurrentUserServiceForUser{
		user:      &shared.CurrentUser{Id: accID, Type: "client", Email: email},
		getClient: client,
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	trainerRepo := &mockUserServiceTrainerRepo{}
	clientRepo := &mockUserServiceClientRepo{}
	notifStub := &userServiceNotificationStub{silentErr: errors.New("fcm down")}

	svc := NewUser(currentSvc, accountRepo, trainerRepo, clientRepo, notifStub, &testLogger{})

	imperial := entities.UnitSystemImperial
	cmd := &commands.UpdateProfileCommand{
		FirstName:   "Jane",
		LastName:    "Smith",
		DateOfBirth: "01-01-1990",
		UnitSystem:  &imperial,
	}

	err := svc.UpdateProfile(context.Background(), cmd)

	require.NoError(t, err, "sync push errors are best-effort and must not fail the request")
	require.NotNil(t, accountRepo.updatedAcct)
	assert.Equal(t, entities.UnitSystemImperial, accountRepo.updatedAcct.UnitSystem)
	assert.Len(t, notifStub.silentCalls, 1)
}

func TestUserService_GetPrivacyConsent_Succeeds(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	account.GrantHealthDataConsent(entities.CurrentHealthDataConsentVersion)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	svc := NewUser(currentSvc, accountRepo, &mockUserServiceTrainerRepo{}, &mockUserServiceClientRepo{}, &userServiceNotificationStub{}, &testLogger{})

	result, err := svc.GetPrivacyConsent(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.HealthDataConsent)
	assert.NotNil(t, result.HealthDataConsentAt)
	assert.NotNil(t, result.HealthDataConsentVersion)
	assert.NotNil(t, result.PrivacyAcceptedAt)
	assert.NotNil(t, result.PrivacyVersion)
	assert.NotNil(t, result.TermsAcceptedAt)
	assert.NotNil(t, result.TermsVersion)
}

func TestUserService_UpdatePrivacyConsent_Withdraw_Succeeds(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	account.GrantHealthDataConsent(entities.CurrentHealthDataConsentVersion)

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	svc := NewUser(currentSvc, accountRepo, &mockUserServiceTrainerRepo{}, &mockUserServiceClientRepo{}, &userServiceNotificationStub{}, &testLogger{})

	result, err := svc.UpdatePrivacyConsent(context.Background(), &commands.UpdatePrivacyConsentCommand{
		ConsentGiven: false,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.HealthDataConsent)
	assert.Nil(t, result.HealthDataConsentAt)
	assert.Nil(t, result.HealthDataConsentVersion)
	require.NotNil(t, accountRepo.updatedAcct)
	assert.Nil(t, accountRepo.updatedAcct.HealthDataConsentAt)
	assert.Nil(t, accountRepo.updatedAcct.HealthDataConsentVersion)
}

func TestUserService_UpdatePrivacyConsent_Grant_Succeeds(t *testing.T) {
	accID := uuid.New()
	email := "client@example.com"
	account := newTestAccount(t, email, "Pass123!", entities.ClientAccount)
	account.HealthDataConsentAt = nil
	account.HealthDataConsentVersion = nil

	currentSvc := &stubCurrentUserServiceForUser{
		user: &shared.CurrentUser{
			Id:            accID,
			Type:          entities.ClientAccount,
			Email:         email,
			HasFreeAccess: false,
		},
	}

	accountRepo := &mockUserServiceAccountRepo{account: account}
	svc := NewUser(currentSvc, accountRepo, &mockUserServiceTrainerRepo{}, &mockUserServiceClientRepo{}, &userServiceNotificationStub{}, &testLogger{})

	result, err := svc.UpdatePrivacyConsent(context.Background(), &commands.UpdatePrivacyConsentCommand{
		ConsentGiven: true,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.HealthDataConsent)
	assert.NotNil(t, result.HealthDataConsentAt)
	assert.NotNil(t, result.HealthDataConsentVersion)
	require.NotNil(t, accountRepo.updatedAcct)
	assert.NotNil(t, accountRepo.updatedAcct.HealthDataConsentAt)
	assert.NotNil(t, accountRepo.updatedAcct.HealthDataConsentVersion)
}

func (n *userServiceNotificationStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *userServiceNotificationStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
