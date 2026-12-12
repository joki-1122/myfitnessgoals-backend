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

type mockClientServiceCurrentUserService struct {
	user         *shared.CurrentUser
	trainer      *entities.Trainer
	trainerErr   error
	getClient    *entities.Client
	getClientErr error
}

func (m *mockClientServiceCurrentUserService) Get(_ context.Context) (*shared.CurrentUser, error) {
	return m.user, nil
}

func (m *mockClientServiceCurrentUserService) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return m.trainer, m.trainerErr
}

func (m *mockClientServiceCurrentUserService) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return m.getClient, m.getClientErr
}

type mockClientServiceAccountRepo struct {
	createErr      error
	createCalled   bool
	transactionErr error
	clientRepo     *mockClientServiceClientRepo
	createdAccount *entities.Account
}

func (m *mockClientServiceAccountRepo) Create(_ context.Context, account *entities.Account) error {
	m.createCalled = true
	m.createdAccount = account
	return m.createErr
}

func (m *mockClientServiceAccountRepo) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return nil, nil
}

func (m *mockClientServiceAccountRepo) Update(_ context.Context, _ *entities.Account) error {
	return nil
}

func (m *mockClientServiceAccountRepo) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *mockClientServiceAccountRepo) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (m *mockClientServiceAccountRepo) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (m *mockClientServiceAccountRepo) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (m *mockClientServiceAccountRepo) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockClientServiceAccountRepo) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockClientServiceAccountRepo) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *mockClientServiceAccountRepo) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (m *mockClientServiceAccountRepo) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (m *mockClientServiceAccountRepo) TransactionWithClient(ctx context.Context, fn func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	if m.transactionErr != nil {
		return m.transactionErr
	}
	clientRepo := m.clientRepo
	if clientRepo == nil {
		clientRepo = &mockClientServiceClientRepo{}
	}
	return fn(ctx, m, clientRepo)
}

func (m *mockClientServiceAccountRepo) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (m *mockClientServiceAccountRepo) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (m *mockClientServiceAccountRepo) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockClientServiceAccountRepo) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockClientServiceAccountRepo) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockClientServiceAccountRepo) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type mockClientServiceClientRepo struct {
	client           *entities.Client
	clientByEmail    *entities.Client
	clientByEmailErr error
	createErr        error
	createCalled     bool
	updateErr        error
	updatedCl        *entities.Client
}

func (m *mockClientServiceClientRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}

func (m *mockClientServiceClientRepo) Create(ctx context.Context, client *entities.Client) error {
	m.createCalled = true
	m.client = client
	return m.createErr
}

func (m *mockClientServiceClientRepo) GetClientById(_ context.Context, _ uuid.UUID) (*entities.Client, error) {
	return m.client, nil
}

func (m *mockClientServiceClientRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockClientServiceClientRepo) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return m.clientByEmail, m.clientByEmailErr
}

func (m *mockClientServiceClientRepo) Update(ctx context.Context, cl *entities.Client) error {
	m.updatedCl = cl
	return m.updateErr
}

func (m *mockClientServiceClientRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (m *mockClientServiceClientRepo) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (m *mockClientServiceClientRepo) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

type mockClientServiceEmailSender struct {
	sendRegisterCalled bool
	sendRegisterErr    error
}

func (m *mockClientServiceEmailSender) SendResetPassword(_ context.Context, _, _ string) error {
	return nil
}

func (m *mockClientServiceEmailSender) SendRegisterEmail(_ context.Context, _, _, _ string) error {
	m.sendRegisterCalled = true
	return m.sendRegisterErr
}

type mockClientServiceNotificationSvc struct {
	silentSyncCalled bool
	silentSyncErr    error
}

func (m *mockClientServiceNotificationSvc) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	m.silentSyncCalled = true
	return m.silentSyncErr
}

func (m *mockClientServiceNotificationSvc) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (m *mockClientServiceNotificationSvc) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockClientServiceNotificationSvc) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (m *mockClientServiceNotificationSvc) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockClientServiceNotificationSvc) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type mockClientServiceAnalyticsRepo struct {
	createMeasurementCalled bool
	createMeasurementErr    error
}

func (m *mockClientServiceAnalyticsRepo) GetClientWorkouts(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time) ([]repositories.ClientWorkoutRow, error) {
	return nil, nil
}

func (m *mockClientServiceAnalyticsRepo) GetClientHistorySummaryStats(_ context.Context, _ uuid.UUID, _, _ time.Time) (repositories.ClientHistorySummaryStats, error) {
	return repositories.ClientHistorySummaryStats{}, nil
}

func (m *mockClientServiceAnalyticsRepo) GetClientExerciseRows(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time, _ []uuid.UUID) ([]repositories.ClientExerciseRow, error) {
	return nil, nil
}

func (m *mockClientServiceAnalyticsRepo) GetClientSetRows(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time, _ []uuid.UUID) ([]repositories.ClientSetRow, error) {
	return nil, nil
}

func (m *mockClientServiceAnalyticsRepo) ListActiveContractClientIDsMissingBodyMeasurementSince(_ context.Context, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}

func (m *mockClientServiceAnalyticsRepo) MarkMeasurementReminderSent(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

func (m *mockClientServiceAnalyticsRepo) CreateClientBodyMeasurement(_ context.Context, measurement *entities.ClientBodyMeasurement) error {
	m.createMeasurementCalled = true
	return m.createMeasurementErr
}

func (m *mockClientServiceAnalyticsRepo) ListClientBodyMeasurements(_ context.Context, _ uuid.UUID, _, _ *time.Time, _ int) ([]entities.ClientBodyMeasurement, error) {
	return nil, nil
}

func (m *mockClientServiceAnalyticsRepo) CreateClientReadinessEntry(_ context.Context, _ *entities.ClientReadinessEntry) error {
	return nil
}

func (m *mockClientServiceAnalyticsRepo) ListClientReadinessEntries(_ context.Context, _ uuid.UUID, _, _ *time.Time, _ int) ([]entities.ClientReadinessEntry, error) {
	return nil, nil
}

func (m *mockClientServiceAnalyticsRepo) CreateClientGoalPhase(_ context.Context, _ *entities.ClientGoalPhase) error {
	return nil
}

func (m *mockClientServiceAnalyticsRepo) ListClientGoalPhases(_ context.Context, _ uuid.UUID, _ *time.Time) ([]entities.ClientGoalPhase, error) {
	return nil, nil
}

// --- Test Helper Functions ---

func newTestClientForClientService(t *testing.T) *entities.Client {
	t.Helper()
	client, err := entities.NewClient("John", "Doe", "male", 80000, 1800, "01-01-1990")
	require.NoError(t, err)
	return client
}

// --- Tests for ClientService.RegisterClient ---

func TestClientService_RegisterClient_ValidInput_Succeeds(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{clientRepo: clientRepo}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-1990",
		Email:               "john@example.com",
		Password:            "StrongPass123!",
		Country:             "US",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	result, err := svc.RegisterClient(context.Background(), cmd)

	assert.NoError(t, err)
	assert.True(t, clientRepo.createCalled)
	assert.True(t, accountRepo.createCalled)
	assert.True(t, emailSender.sendRegisterCalled)
	// #355: the new client is logged in straight away, email not yet confirmed.
	require.NotNil(t, result)
	assert.NotEmpty(t, result.AuthToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Equal(t, entities.ClientAccount, result.AccountType)
	assert.False(t, result.EmailConfirmed)
}

func TestClientService_RegisterClient_NormalizesEmailBeforePersisting(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{clientRepo: clientRepo}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-1990",
		Email:               " John@Example.com ",
		Password:            "StrongPass123!",
		Country:             "US",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, accountRepo.createdAccount)
	assert.Equal(t, "john@example.com", string(accountRepo.createdAccount.Email))
}

func TestClientService_RegisterClient_DuplicateEmail_ReturnsConflictError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{
		clientRepo: clientRepo,
		createErr:  &uniqueViolationError{},
	}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-1990",
		Email:               "john@example.com",
		Password:            "StrongPass123!",
		Country:             "US",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrDuplicateEmail, appErr.Code)
}

func TestClientService_RegisterClient_NoCountry_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-1990",
		Email:               "john@example.com",
		Password:            "StrongPass123!",
		Country:             "",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	assert.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
}

func TestClientService_RegisterClient_InvalidEmail_ReturnsValidationError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-1990",
		Email:               "invalid-email",
		Password:            "StrongPass123!",
		Country:             "US",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	assert.Error(t, err)
}

func TestClientService_RegisterClient_Underage_ReturnsTranslatedValidationError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-2012",
		Email:               "john@example.com",
		Password:            "StrongPass123!",
		Country:             "HR",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	assert.Error(t, err)
	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
	assert.Equal(t, "user_age_validation_older_than", appErr.Message)
	assert.Equal(t, "user_age_validation_older_than", appErr.Fields["date_of_birth"])
	assert.False(t, clientRepo.createCalled)
	assert.False(t, accountRepo.createCalled)
}

func TestClientService_RegisterClient_OmittedHeightWeight_Succeeds(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{clientRepo: clientRepo}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       0,
		HeightInMillimeters: 0,
		DateOfBirth:         "01-01-1990",
		Email:               "john@example.com",
		Password:            "StrongPass123!",
		Country:             "US",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	assert.NoError(t, err)
	assert.True(t, clientRepo.createCalled)
	assert.True(t, accountRepo.createCalled)
}

func TestClientService_RegisterClient_TransactionFails_PropagatesError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{}
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{
		transactionErr: errors.New("transaction failed"),
		clientRepo:     clientRepo,
	}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.RegisterClientCommand{
		FirstName:           "John",
		LastName:            "Doe",
		Sex:                 "male",
		WeightInGrams:       80000,
		HeightInMillimeters: 1800,
		DateOfBirth:         "01-01-1990",
		Email:               "john@example.com",
		Password:            "StrongPass123!",
		Country:             "US",
		TermsAccepted:       true,
		PrivacyAccepted:     true,
		HealthDataConsent:   true,
	}

	_, err := svc.RegisterClient(context.Background(), cmd)

	assert.Error(t, err)
}

// --- Tests for ClientService.GetCurrentClient ---

func TestClientService_GetCurrentClient_ReturnsClient(t *testing.T) {
	client := newTestClientForClientService(t)

	currentSvc := &mockClientServiceCurrentUserService{
		getClient: client,
	}

	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{client: client}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	result, err := svc.GetCurrentClient(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, client.Id, result.Id)
}

func TestClientService_GetCurrentClient_CurrentUserFails_PropagatesError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{
		getClientErr: apperrors.NewNotFoundError(apperrors.ErrClientNotFound, "client not found"),
	}

	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	result, err := svc.GetCurrentClient(context.Background())

	assert.Nil(t, result)
	assert.Error(t, err)
}

// --- Tests for ClientService.UpdateMeasurements ---

func TestClientService_UpdateMeasurements_Succeeds(t *testing.T) {
	client := newTestClientForClientService(t)

	currentSvc := &mockClientServiceCurrentUserService{
		getClient: client,
	}

	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{client: client}
	emailSender := &mockClientServiceEmailSender{}
	analyticsRepo := &mockClientServiceAnalyticsRepo{}
	notifSvc := &mockClientServiceNotificationSvc{}

	svc := NewClient(clientRepo, accountRepo, analyticsRepo, notifSvc, currentSvc, emailSender, &testLogger{})

	cmd := &commands.UpdateMeasurementsCommand{
		WeightInGrams:       82000,
		HeightInMillimeters: 1820,
	}

	err := svc.UpdateMeasurements(context.Background(), cmd)

	assert.NoError(t, err)
	assert.NotNil(t, clientRepo.updatedCl)
	assert.True(t, analyticsRepo.createMeasurementCalled, "syncToAnalytics should create a body measurement record")
	assert.True(t, notifSvc.silentSyncCalled, "UpdateMeasurements should send SilentSync notification")
}

func TestClientService_UpdateMeasurements_GetCurrentClientFails_PropagatesError(t *testing.T) {
	currentSvc := &mockClientServiceCurrentUserService{
		getClientErr: apperrors.NewNotFoundError(apperrors.ErrClientNotFound, "client not found"),
	}

	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.UpdateMeasurementsCommand{
		WeightInGrams:       82000,
		HeightInMillimeters: 1820,
	}

	err := svc.UpdateMeasurements(context.Background(), cmd)

	assert.Error(t, err)
}

func TestClientService_UpdateMeasurements_UpdateFails_PropagatesError(t *testing.T) {
	client := newTestClientForClientService(t)

	currentSvc := &mockClientServiceCurrentUserService{
		getClient: client,
	}

	accountRepo := &mockClientServiceAccountRepo{}
	clientRepo := &mockClientServiceClientRepo{
		client:    client,
		updateErr: errors.New("database error"),
	}
	emailSender := &mockClientServiceEmailSender{}

	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, emailSender, &testLogger{})

	cmd := &commands.UpdateMeasurementsCommand{
		WeightInGrams:       82000,
		HeightInMillimeters: 1820,
	}

	err := svc.UpdateMeasurements(context.Background(), cmd)

	assert.Error(t, err)
}

// --- Tests for ClientService.FindClientByEmail ---

func TestClientService_FindClientByEmail(t *testing.T) {
	client := newTestClientForClientService(t)
	trainer := &entities.Trainer{Id: uuid.New()}

	tests := []struct {
		name          string
		email         string
		trainer       *entities.Trainer
		trainerErr    error
		clientByEmail *entities.Client
		emailErr      error
		wantErr       bool
		errCode       string
	}{
		{
			name:          "Success",
			email:         "john@example.com",
			trainer:       trainer,
			clientByEmail: client,
			wantErr:       false,
		},
		{
			name:       "TrainerAuthFails",
			email:      "john@example.com",
			trainerErr: apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "unauthorized"),
			wantErr:    true,
		},
		{
			name:    "InvalidEmailFormat",
			email:   "not-an-email",
			trainer: trainer,
			wantErr: true,
		},
		{
			name:     "ClientNotFound",
			email:    "missing@example.com",
			trainer:  trainer,
			emailErr: apperrors.NewNotFoundError(apperrors.ErrClientNotFound, "client_not_found"),
			wantErr:  true,
			errCode:  "client_not_found",
		},
		{
			name:     "UnexpectedRepoError",
			email:    "john@example.com",
			trainer:  trainer,
			emailErr: errors.New("database connection lost"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			currentSvc := &mockClientServiceCurrentUserService{
				trainer:    tt.trainer,
				trainerErr: tt.trainerErr,
			}
			clientRepo := &mockClientServiceClientRepo{
				clientByEmail:    tt.clientByEmail,
				clientByEmailErr: tt.emailErr,
			}
			accountRepo := &mockClientServiceAccountRepo{}

			svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{}, currentSvc, &mockClientServiceEmailSender{}, &testLogger{})

			result, err := svc.FindClientByEmail(context.Background(), tt.email)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errCode != "" {
					var appErr *apperrors.AppError
					assert.True(t, errors.As(err, &appErr))
					assert.Equal(t, tt.errCode, appErr.Message)
				}
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, client.Id, result.Id)
			assert.Equal(t, client.FirstName, result.FirstName)
			assert.Equal(t, client.LastName, result.LastName)
		})
	}
}

func (m *mockClientServiceNotificationSvc) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *mockClientServiceNotificationSvc) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
