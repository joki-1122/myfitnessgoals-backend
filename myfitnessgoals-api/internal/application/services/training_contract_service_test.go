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
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// Stub implementations for testing

type stubContractCurrentUserService struct {
	user *shared.CurrentUser
	err  error
}

func (s *stubContractCurrentUserService) Get(_ context.Context) (*shared.CurrentUser, error) {
	return s.user, s.err
}

func (s *stubContractCurrentUserService) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.user != nil && s.user.Type == entities.TrainerAccount {
		return &entities.Trainer{Id: s.user.Id}, nil
	}
	return nil, errors.New("user is not trainer")
}

func (s *stubContractCurrentUserService) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.user != nil && s.user.Type == entities.ClientAccount {
		return &entities.Client{Id: s.user.Id}, nil
	}
	return nil, errors.New("user is not client")
}

// mockContractNotificationService captures calls for verification
type mockContractNotificationService struct {
	silentSyncCalls []silentSyncCall
	pushSyncCalls   []pushSyncCall
}

type silentSyncCall struct {
	accountIds  uuid.UUIDs
	syncTargets []string
}

type pushSyncCall struct {
	accountIds  uuid.UUIDs
	title       string
	body        string
	syncTargets []string
}

func (m *mockContractNotificationService) SilentSync(_ context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	m.silentSyncCalls = append(m.silentSyncCalls, silentSyncCall{
		accountIds:  accountIds,
		syncTargets: syncTargets,
	})
	return nil
}

func (m *mockContractNotificationService) PushSync(_ context.Context, accountIds uuid.UUIDs, title, body string, syncTargets ...string) error {
	m.pushSyncCalls = append(m.pushSyncCalls, pushSyncCall{
		accountIds:  accountIds,
		title:       title,
		body:        body,
		syncTargets: syncTargets,
	})
	return nil
}

func (m *mockContractNotificationService) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockContractNotificationService) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (m *mockContractNotificationService) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (m *mockContractNotificationService) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

// stubContractRepository for testing
type stubContractRepository struct {
	contract *entities.TrainingContract
	err      error
}

func (r *stubContractRepository) Create(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}

func (r *stubContractRepository) SyncTrainerTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepository) SyncClientTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepository) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return r.contract, r.err
}

func (r *stubContractRepository) Update(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}

func (r *stubContractRepository) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _, _ string) ([]entities.TrainingContract, int64, error) {
	return nil, 0, nil
}

func (r *stubContractRepository) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (r *stubContractRepository) HasActiveContract(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (r *stubContractRepository) GetExpiredActiveContracts(_ context.Context) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepository) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

// Stub client repository
type stubContractClientRepository struct {
	exists bool
}

func (r *stubContractClientRepository) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}
func (r *stubContractClientRepository) Create(_ context.Context, _ *entities.Client) error {
	return nil
}
func (r *stubContractClientRepository) GetClientById(_ context.Context, _ uuid.UUID) (*entities.Client, error) {
	return nil, nil
}
func (r *stubContractClientRepository) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}
func (r *stubContractClientRepository) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (r *stubContractClientRepository) Update(_ context.Context, _ *entities.Client) error {
	return nil
}
func (r *stubContractClientRepository) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return r.exists, nil
}

func (r *stubContractClientRepository) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (r *stubContractClientRepository) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

// Stub trainer repository
type stubContractTrainerRepository struct {
	hasFreeAccess bool
}

func (r *stubContractTrainerRepository) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (r *stubContractTrainerRepository) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (r *stubContractTrainerRepository) GetByTrainerId(_ context.Context, id uuid.UUID) (*entities.Trainer, error) {
	return &entities.Trainer{
		Id:      id,
		Account: &entities.Account{Id: id, HasFreeAccess: r.hasFreeAccess},
	}, nil
}

func (r *stubContractTrainerRepository) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}

func (r *stubContractTrainerRepository) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *stubContractTrainerRepository) Create(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (r *stubContractTrainerRepository) Update(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (r *stubContractTrainerRepository) CountTotal(_ context.Context) (int64, error) {
	return 0, nil
}

func (r *stubContractTrainerRepository) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (r *stubContractTrainerRepository) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (r *stubContractTrainerRepository) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (r *stubContractTrainerRepository) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

// Test logger
type contractTestLogger struct{}

func (l *contractTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *contractTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *contractTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *contractTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *contractTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *contractTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *contractTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *contractTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *contractTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// stubSubscriptionServiceForContract implements interfaces.SubscriptionService for testing
type stubSubscriptionServiceForContract struct {
	plan                  string
	invalidatedTrainerIDs []uuid.UUID
}

func (s *stubSubscriptionServiceForContract) Create(_ context.Context, _ *commands.CreateSubscriptionCommand) (*string, error) {
	return nil, nil
}

func (s *stubSubscriptionServiceForContract) GetPlans(_ context.Context) (any, error) {
	return nil, nil
}

func (s *stubSubscriptionServiceForContract) ProcessWebhook(_ context.Context, _ []byte, _ string) error {
	return nil
}

func (s *stubSubscriptionServiceForContract) CheckIsSubscriptionActive(_ context.Context) (bool, error) {
	return true, nil
}

func (s *stubSubscriptionServiceForContract) GetPlanForTrainer(_ context.Context, _ uuid.UUID) (string, error) {
	return s.plan, nil
}

func (s *stubSubscriptionServiceForContract) GetTrainerClientLimit(_ context.Context) (*dtos.TrainerClientLimitDTO, error) {
	return nil, nil
}

func (s *stubSubscriptionServiceForContract) GetSubscriptionStatus(_ context.Context) (*dtos.SubscriptionStatusDTO, error) {
	return nil, nil
}

func (s *stubSubscriptionServiceForContract) InvalidateSubscriptionCache(_ context.Context, trainerID uuid.UUID) {
	s.invalidatedTrainerIDs = append(s.invalidatedTrainerIDs, trainerID)
}

// Verify interface compliance
var _ interfaces.SubscriptionService = (*stubSubscriptionServiceForContract)(nil)

// stubContractRepositoryWithActiveCount wraps stubContractRepository with configurable active count
type stubContractRepositoryWithActiveCount struct {
	stubContractRepository
	activeCount      int
	countActiveCalls int
}

func (r *stubContractRepositoryWithActiveCount) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	r.countActiveCalls++
	return r.activeCount, nil
}

// --- Tests for New ---

func TestTrainingContractService_New_Success_ClientInitiated(t *testing.T) {
	clientID := uuid.New()
	trainerID := uuid.New()

	mockNotif := &mockContractNotificationService{}
	subService := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{
				Id:   clientID,
				Type: entities.ClientAccount,
			},
		},
		notificationService: mockNotif,
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	cmd := &commands.NewTrainingContractCommand{
		TrainerId: trainerID,
		StartDate: time.Now().AddDate(0, 0, 1).Format("02-01-2006"),
		EndDate:   time.Now().AddDate(0, 1, 1).Format("02-01-2006"),
	}

	err := svc.New(context.Background(), cmd)

	require.NoError(t, err)
	require.Len(t, mockNotif.silentSyncCalls, 1)
	require.Len(t, mockNotif.pushSyncCalls, 1)
	assert.Equal(t, []uuid.UUID{trainerID}, subService.invalidatedTrainerIDs)
}

func TestTrainingContractService_New_Success_TrainerInitiated(t *testing.T) {
	clientID := uuid.New()
	trainerID := uuid.New()

	mockNotif := &mockContractNotificationService{}
	subService := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{
				Id:   trainerID,
				Type: entities.TrainerAccount,
			},
		},
		notificationService: mockNotif,
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	cmd := &commands.NewTrainingContractCommand{
		ClientId:  clientID,
		StartDate: time.Now().AddDate(0, 0, 1).Format("02-01-2006"),
		EndDate:   time.Now().AddDate(0, 1, 1).Format("02-01-2006"),
	}

	err := svc.New(context.Background(), cmd)

	require.NoError(t, err)
	require.Len(t, mockNotif.silentSyncCalls, 1)
	require.Len(t, mockNotif.pushSyncCalls, 1)
	assert.Equal(t, clientID, mockNotif.pushSyncCalls[0].accountIds[0])
}

func TestTrainingContractService_New_TrainerNotFound(t *testing.T) {
	svc := &TrainingContractService{
		dashboardCache:      &noopDashboardCache{},
		contractRepo:        &stubContractRepository{},
		trainerRepo:         &trainerExistsFalseRepo{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount}},
		notificationService: &mockContractNotificationService{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	cmd := &commands.NewTrainingContractCommand{
		TrainerId: uuid.New(),
		StartDate: time.Now().AddDate(0, 0, 1).Format("02-01-2006"),
		EndDate:   time.Now().AddDate(0, 1, 1).Format("02-01-2006"),
	}

	err := svc.New(context.Background(), cmd)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "trainer_not_found")
}

type trainerExistsFalseRepo struct{}

func (r *trainerExistsFalseRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}
func (r *trainerExistsFalseRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}
func (r *trainerExistsFalseRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	return nil, nil
}
func (r *trainerExistsFalseRepo) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}
func (r *trainerExistsFalseRepo) Delete(_ context.Context, _ uuid.UUID) error         { return nil }
func (r *trainerExistsFalseRepo) Create(_ context.Context, _ *entities.Trainer) error { return nil }
func (r *trainerExistsFalseRepo) Update(_ context.Context, _ *entities.Trainer) error { return nil }
func (r *trainerExistsFalseRepo) CountTotal(_ context.Context) (int64, error)         { return 0, nil }
func (r *trainerExistsFalseRepo) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (r *trainerExistsFalseRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (r *trainerExistsFalseRepo) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (r *trainerExistsFalseRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

func TestTrainingContractService_New_DuplicateContract(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()

	mockNotif := &mockContractNotificationService{}
	subService := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepositoryWithExists{exists: true},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		notificationService: mockNotif,
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	cmd := &commands.NewTrainingContractCommand{
		TrainerId: trainerID,
		StartDate: time.Now().AddDate(0, 0, 1).Format("02-01-2006"),
		EndDate:   time.Now().AddDate(0, 1, 1).Format("02-01-2006"),
	}

	err := svc.New(context.Background(), cmd)

	require.Error(t, err)
}

type stubContractRepositoryWithExists struct {
	stubContractRepository
	exists bool
}

func (r *stubContractRepositoryWithExists) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return r.exists, nil
}

// --- Tests for Accept ---

func TestTrainingContractService_Accept_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByClient,
	}

	mockNotif := &mockContractNotificationService{}
	subService := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{contract: contract},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		notificationService: mockNotif,
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	cmd := &commands.AcceptTrainingContractCommand{TrainingContractId: contractID}

	err := svc.Accept(context.Background(), cmd)

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Active, contract.ContractStatus)
	require.Len(t, mockNotif.silentSyncCalls, 1)
	require.Len(t, mockNotif.pushSyncCalls, 1)
	assert.Equal(t, []uuid.UUID{trainerID}, subService.invalidatedTrainerIDs)
}

func TestTrainingContractService_Accept_GetTrainerFails(t *testing.T) {
	contractID := uuid.New()

	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: nil,
			err:  errors.New("not authenticated"),
		},
		notificationService: &mockContractNotificationService{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: contractID})

	require.Error(t, err)
}

func TestTrainingContractService_Accept_ContractNotFound(t *testing.T) {
	trainerID := uuid.New()

	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{err: errors.New("not found")},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		notificationService: &mockContractNotificationService{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: uuid.New()})

	require.Error(t, err)
}

func TestTrainingContractService_Accept_UnauthorizedDoesNotLeakClientLimit(t *testing.T) {
	trainerID := uuid.New()
	otherTrainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByClient,
	}
	contractRepo := &stubContractRepositoryWithActiveCount{
		stubContractRepository: stubContractRepository{contract: contract},
		activeCount:            3,
	}

	svc := &TrainingContractService{
		contractRepo:        contractRepo,
		trainerRepo:         &stubContractTrainerRepository{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: otherTrainerID, Type: entities.TrainerAccount}},
		notificationService: &mockContractNotificationService{},
		dashboardCache:      &noopDashboardCache{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "free"},
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: contractID})

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
	assert.Equal(t, 0, contractRepo.countActiveCalls)
	assert.Equal(t, valueobjects.Pending, contract.ContractStatus)
}

// --- Tests for Reject ---

func TestTrainingContractService_Reject_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByClient,
	}

	mockNotif := &mockContractNotificationService{}
	subService := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{contract: contract},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		notificationService: mockNotif,
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	err := svc.Reject(context.Background(), &commands.RejectTrainingContractCommand{TrainingContractId: contractID})

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Rejected, contract.ContractStatus)
	require.Len(t, mockNotif.silentSyncCalls, 1)
	require.Len(t, mockNotif.pushSyncCalls, 1)
	assert.Equal(t, []uuid.UUID{trainerID}, subService.invalidatedTrainerIDs)
}

func TestTrainingContractService_Reject_GetTrainerFails(t *testing.T) {
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			err: errors.New("not authenticated"),
		},
		notificationService: &mockContractNotificationService{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	err := svc.Reject(context.Background(), &commands.RejectTrainingContractCommand{TrainingContractId: uuid.New()})

	require.Error(t, err)
}

// --- Tests for GetPaginated ---

func TestTrainingContractService_GetPaginated_Success(t *testing.T) {
	trainerID := uuid.New()

	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		notificationService: &mockContractNotificationService{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	result, err := svc.GetPaginated(context.Background(), 1, 20, "", "")

	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)
}

func TestTrainingContractService_GetPaginated_GetUserFails(t *testing.T) {
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			err: errors.New("not authenticated"),
		},
		notificationService: &mockContractNotificationService{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	_, err := svc.GetPaginated(context.Background(), 1, 20, "", "")

	require.Error(t, err)
}

// --- Tests for Cancel ---

func TestTrainingContractService_Cancel_TrainerCancels_SyncsBothPartiesAndNotifiesClient(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Active,
		InitiatedBy:    entities.InitiatedByClient,
	}

	mockNotif := &mockContractNotificationService{}
	subService := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{contract: contract},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{
				Id:   trainerID,
				Type: entities.TrainerAccount,
			},
		},
		notificationService: mockNotif,
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	cmd := &commands.CancelTrainingContractCommand{
		TrainingContractId: contractID,
	}

	err := svc.Cancel(context.Background(), cmd)

	require.NoError(t, err)

	// Verify contract status changed to cancelled
	assert.Equal(t, valueobjects.Cancelled, contract.ContractStatus)

	// Verify SilentSync was called with BOTH client and trainer
	require.Len(t, mockNotif.silentSyncCalls, 1, "SilentSync should be called once")
	silentSyncCall := mockNotif.silentSyncCalls[0]
	assert.Len(t, silentSyncCall.accountIds, 2, "SilentSync should include both parties")
	assert.Contains(t, silentSyncCall.accountIds, clientID, "SilentSync should include client")
	assert.Contains(t, silentSyncCall.accountIds, trainerID, "SilentSync should include trainer")

	// Verify PushSync was sent to CLIENT (the other party)
	require.Len(t, mockNotif.pushSyncCalls, 1, "PushSync should be called once")
	pushSyncCall := mockNotif.pushSyncCalls[0]
	assert.Len(t, pushSyncCall.accountIds, 1, "PushSync should be sent to one party")
	assert.Contains(t, pushSyncCall.accountIds, clientID, "PushSync should be sent to client (not trainer)")
	assert.NotContains(t, pushSyncCall.accountIds, trainerID, "PushSync should NOT be sent to trainer (they cancelled)")
	assert.Equal(t, []uuid.UUID{trainerID}, subService.invalidatedTrainerIDs)
}

func TestTrainingContractService_Cancel_ClientCancels_SyncsBothPartiesAndNotifiesTrainer(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Active,
		InitiatedBy:    entities.InitiatedByClient,
	}

	mockNotif := &mockContractNotificationService{}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{contract: contract},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{
				Id:   clientID,
				Type: entities.ClientAccount,
			},
		},
		notificationService: mockNotif,
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	cmd := &commands.CancelTrainingContractCommand{
		TrainingContractId: contractID,
	}

	err := svc.Cancel(context.Background(), cmd)

	require.NoError(t, err)

	// Verify contract status changed to cancelled
	assert.Equal(t, valueobjects.Cancelled, contract.ContractStatus)

	// Verify SilentSync was called with BOTH client and trainer
	require.Len(t, mockNotif.silentSyncCalls, 1, "SilentSync should be called once")
	silentSyncCall := mockNotif.silentSyncCalls[0]
	assert.Len(t, silentSyncCall.accountIds, 2, "SilentSync should include both parties")
	assert.Contains(t, silentSyncCall.accountIds, clientID, "SilentSync should include client")
	assert.Contains(t, silentSyncCall.accountIds, trainerID, "SilentSync should include trainer")

	// Verify PushSync was sent to TRAINER (the other party)
	require.Len(t, mockNotif.pushSyncCalls, 1, "PushSync should be called once")
	pushSyncCall := mockNotif.pushSyncCalls[0]
	assert.Len(t, pushSyncCall.accountIds, 1, "PushSync should be sent to one party")
	assert.Contains(t, pushSyncCall.accountIds, trainerID, "PushSync should be sent to trainer (not client)")
	assert.NotContains(t, pushSyncCall.accountIds, clientID, "PushSync should NOT be sent to client (they cancelled)")
}

func TestTrainingContractService_Accept_TrainerInitiated_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByTrainer,
	}

	mockNotif := &mockContractNotificationService{}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{contract: contract},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		notificationService: mockNotif,
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	cmd := &commands.AcceptTrainingContractCommand{TrainingContractId: contractID}

	err := svc.Accept(context.Background(), cmd)

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Active, contract.ContractStatus)
}

func TestTrainingContractService_Reject_TrainerInitiated_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByTrainer,
	}

	mockNotif := &mockContractNotificationService{}
	svc := &TrainingContractService{
		dashboardCache: &noopDashboardCache{},
		contractRepo:   &stubContractRepository{contract: contract},
		trainerRepo:    &stubContractTrainerRepository{},
		clientRepo:     &stubContractClientRepository{exists: true},
		currentUserService: &stubContractCurrentUserService{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		notificationService: mockNotif,
		subscriptionService: &stubSubscriptionServiceForContract{plan: "pro"},
		logger:              &contractTestLogger{},
	}

	cmd := &commands.RejectTrainingContractCommand{TrainingContractId: contractID}

	err := svc.Reject(context.Background(), cmd)

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Rejected, contract.ContractStatus)
}

func TestTrainingContractService_Accept_ClientLimitReached_ReturnsError(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByClient,
	}

	contractRepo := &stubContractRepositoryWithActiveCount{
		stubContractRepository: stubContractRepository{contract: contract},
		activeCount:            3,
	}

	subService := &stubSubscriptionServiceForContract{plan: "free"}

	svc := &TrainingContractService{
		contractRepo:        contractRepo,
		trainerRepo:         &stubContractTrainerRepository{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		notificationService: &mockContractNotificationService{},
		dashboardCache:      &noopDashboardCache{},
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{
		TrainingContractId: contractID,
	})

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientLimitReached, appErr.Code)
	assert.Equal(t, 3, appErr.Fields["current_count"])
	assert.Equal(t, 3, appErr.Fields["max_allowed"])
	assert.Equal(t, "free", appErr.Fields["plan"])
}

func TestTrainingContractService_Accept_TrainerHasFreeAccess_BypassesLimit(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByClient,
	}

	contractRepo := &stubContractRepositoryWithActiveCount{
		stubContractRepository: stubContractRepository{contract: contract},
		activeCount:            3,
	}

	svc := &TrainingContractService{
		contractRepo:        contractRepo,
		trainerRepo:         &stubContractTrainerRepository{hasFreeAccess: true},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		notificationService: &mockContractNotificationService{},
		dashboardCache:      &noopDashboardCache{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "free"},
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{
		TrainingContractId: contractID,
	})

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Active, contract.ContractStatus)
}

func TestTrainingContractService_Accept_ClientAcceptor_TrainerOverLimit_NoLeak(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	// Trainer-initiated contract: client is the acceptor. The trainer is at
	// their plan limit, but the limit error must not leak to the client.
	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByTrainer,
	}

	contractRepo := &stubContractRepositoryWithActiveCount{
		stubContractRepository: stubContractRepository{contract: contract},
		activeCount:            3,
	}

	svc := &TrainingContractService{
		contractRepo:        contractRepo,
		trainerRepo:         &stubContractTrainerRepository{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount}},
		notificationService: &mockContractNotificationService{},
		dashboardCache:      &noopDashboardCache{},
		subscriptionService: &stubSubscriptionServiceForContract{plan: "free"},
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{
		TrainingContractId: contractID,
	})

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Active, contract.ContractStatus)
	assert.Equal(t, 0, contractRepo.countActiveCalls, "limit check must not run when a client is the acceptor")
}

func TestTrainingContractService_Accept_UnderLimit_Succeeds(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contract := &entities.TrainingContract{
		Id:             contractID,
		ClientId:       clientID,
		TrainerId:      trainerID,
		ContractStatus: valueobjects.Pending,
		InitiatedBy:    entities.InitiatedByClient,
	}

	contractRepo := &stubContractRepositoryWithActiveCount{
		stubContractRepository: stubContractRepository{contract: contract},
		activeCount:            2,
	}

	subService := &stubSubscriptionServiceForContract{plan: "free"}
	mockNotif := &mockContractNotificationService{}
	svc := &TrainingContractService{
		contractRepo:        contractRepo,
		trainerRepo:         &stubContractTrainerRepository{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		notificationService: mockNotif,
		dashboardCache:      &noopDashboardCache{},
		subscriptionService: subService,
		logger:              &contractTestLogger{},
	}

	err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{
		TrainingContractId: contractID,
	})

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Active, contract.ContractStatus)
}

func TestTrainingContractService_Accept_EnforcesEachPlanTierLimit(t *testing.T) {
	tests := []struct {
		plan  string
		limit int
	}{
		{plan: "free", limit: 3},
		{plan: "starter", limit: 10},
		{plan: "pro", limit: 25},
		{plan: "business", limit: 50},
		{plan: "elite", limit: 75},
	}

	for _, tt := range tests {
		t.Run(tt.plan, func(t *testing.T) {
			trainerID := uuid.New()
			clientID := uuid.New()
			contractID := uuid.New()
			contract := &entities.TrainingContract{
				Id:             contractID,
				ClientId:       clientID,
				TrainerId:      trainerID,
				ContractStatus: valueobjects.Pending,
				InitiatedBy:    entities.InitiatedByClient,
			}

			svc := &TrainingContractService{
				contractRepo: &stubContractRepositoryWithActiveCount{
					stubContractRepository: stubContractRepository{contract: contract},
					activeCount:            tt.limit,
				},
				trainerRepo:         &stubContractTrainerRepository{},
				clientRepo:          &stubContractClientRepository{exists: true},
				currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
				notificationService: &mockContractNotificationService{},
				dashboardCache:      &noopDashboardCache{},
				subscriptionService: &stubSubscriptionServiceForContract{plan: tt.plan},
				logger:              &contractTestLogger{},
			}

			err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: contractID})

			require.Error(t, err)
			var appErr *apperrors.AppError
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperrors.ErrClientLimitReached, appErr.Code)
			assert.Equal(t, tt.limit, appErr.Fields["current_count"])
			assert.Equal(t, tt.limit, appErr.Fields["max_allowed"])
			assert.Equal(t, tt.plan, appErr.Fields["plan"])
			assert.Equal(t, valueobjects.Pending, contract.ContractStatus)
		})
	}
}

func TestTrainingContractService_Accept_AllowsEachPlanTierBelowLimit(t *testing.T) {
	tests := []struct {
		plan  string
		limit int
	}{
		{plan: "free", limit: 3},
		{plan: "starter", limit: 10},
		{plan: "pro", limit: 25},
		{plan: "business", limit: 50},
		{plan: "elite", limit: 75},
	}

	for _, tt := range tests {
		t.Run(tt.plan, func(t *testing.T) {
			trainerID := uuid.New()
			clientID := uuid.New()
			contractID := uuid.New()
			contract := &entities.TrainingContract{
				Id:             contractID,
				ClientId:       clientID,
				TrainerId:      trainerID,
				ContractStatus: valueobjects.Pending,
				InitiatedBy:    entities.InitiatedByClient,
			}

			svc := &TrainingContractService{
				contractRepo: &stubContractRepositoryWithActiveCount{
					stubContractRepository: stubContractRepository{contract: contract},
					activeCount:            tt.limit - 1,
				},
				trainerRepo:         &stubContractTrainerRepository{},
				clientRepo:          &stubContractClientRepository{exists: true},
				currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
				notificationService: &mockContractNotificationService{},
				dashboardCache:      &noopDashboardCache{},
				subscriptionService: &stubSubscriptionServiceForContract{plan: tt.plan},
				logger:              &contractTestLogger{},
			}

			err := svc.Accept(context.Background(), &commands.AcceptTrainingContractCommand{TrainingContractId: contractID})

			require.NoError(t, err)
			assert.Equal(t, valueobjects.Active, contract.ContractStatus)
		})
	}
}

func (m *mockContractNotificationService) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

// --- Tests for Withdraw (#353) ---

func newWithdrawTestService(contract *entities.TrainingContract, user *shared.CurrentUser, notif *mockContractNotificationService, sub *stubSubscriptionServiceForContract) *TrainingContractService {
	return &TrainingContractService{
		dashboardCache:      &noopDashboardCache{},
		contractRepo:        &stubContractRepository{contract: contract},
		trainerRepo:         &stubContractTrainerRepository{},
		clientRepo:          &stubContractClientRepository{exists: true},
		currentUserService:  &stubContractCurrentUserService{user: user},
		notificationService: notif,
		subscriptionService: sub,
		logger:              &contractTestLogger{},
	}
}

func TestTrainingContractService_Withdraw_ClientInitiated_NotifiesTrainer(t *testing.T) {
	trainerID, clientID := uuid.New(), uuid.New()
	contract := &entities.TrainingContract{
		Id: uuid.New(), ClientId: clientID, TrainerId: trainerID,
		ContractStatus: valueobjects.Pending, InitiatedBy: entities.InitiatedByClient,
	}
	notif := &mockContractNotificationService{}
	sub := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := newWithdrawTestService(contract, &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount}, notif, sub)

	err := svc.Withdraw(context.Background(), &commands.WithdrawTrainingContractCommand{TrainingContractId: contract.Id})

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Withdrawn, contract.ContractStatus)

	require.Len(t, notif.silentSyncCalls, 1)
	assert.Equal(t, uuid.UUIDs{clientID}, notif.silentSyncCalls[0].accountIds, "actor gets a silent sync")
	assert.Contains(t, notif.silentSyncCalls[0].syncTargets, SyncTrainingContracts)

	require.Len(t, notif.pushSyncCalls, 1)
	push := notif.pushSyncCalls[0]
	assert.Equal(t, uuid.UUIDs{trainerID}, push.accountIds, "recipient is told the request was withdrawn")
	assert.Equal(t, "training_contract_withdrawn_title", push.title)
	assert.Equal(t, "training_contract_withdrawn_body", push.body)
	assert.ElementsMatch(t, []string{SyncTrainingContracts, SyncClients}, push.syncTargets)
	assert.Equal(t, []uuid.UUID{trainerID}, sub.invalidatedTrainerIDs)
}

func TestTrainingContractService_Withdraw_TrainerInitiated_NotifiesClient(t *testing.T) {
	trainerID, clientID := uuid.New(), uuid.New()
	contract := &entities.TrainingContract{
		Id: uuid.New(), ClientId: clientID, TrainerId: trainerID,
		ContractStatus: valueobjects.Pending, InitiatedBy: entities.InitiatedByTrainer,
	}
	notif := &mockContractNotificationService{}
	svc := newWithdrawTestService(contract, &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}, notif, &stubSubscriptionServiceForContract{plan: "pro"})

	err := svc.Withdraw(context.Background(), &commands.WithdrawTrainingContractCommand{TrainingContractId: contract.Id})

	require.NoError(t, err)
	assert.Equal(t, valueobjects.Withdrawn, contract.ContractStatus)
	require.Len(t, notif.pushSyncCalls, 1)
	assert.Equal(t, uuid.UUIDs{clientID}, notif.pushSyncCalls[0].accountIds)
	assert.Equal(t, uuid.UUIDs{trainerID}, notif.silentSyncCalls[0].accountIds)
}

func TestTrainingContractService_Withdraw_RecipientForbidden_NoSideEffects(t *testing.T) {
	trainerID, clientID := uuid.New(), uuid.New()
	contract := &entities.TrainingContract{
		Id: uuid.New(), ClientId: clientID, TrainerId: trainerID,
		ContractStatus: valueobjects.Pending, InitiatedBy: entities.InitiatedByClient,
	}
	notif := &mockContractNotificationService{}
	sub := &stubSubscriptionServiceForContract{plan: "pro"}
	svc := newWithdrawTestService(contract, &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}, notif, sub)

	err := svc.Withdraw(context.Background(), &commands.WithdrawTrainingContractCommand{TrainingContractId: contract.Id})

	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
	assert.Equal(t, valueobjects.Pending, contract.ContractStatus)
	assert.Empty(t, notif.silentSyncCalls)
	assert.Empty(t, notif.pushSyncCalls)
	assert.Empty(t, sub.invalidatedTrainerIDs)
}

func TestTrainingContractService_Withdraw_AlreadyAnswered_ReturnsInvalidState(t *testing.T) {
	clientID := uuid.New()
	contract := &entities.TrainingContract{
		Id: uuid.New(), ClientId: clientID, TrainerId: uuid.New(),
		ContractStatus: valueobjects.Active, InitiatedBy: entities.InitiatedByClient,
	}
	notif := &mockContractNotificationService{}
	svc := newWithdrawTestService(contract, &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount}, notif, &stubSubscriptionServiceForContract{plan: "pro"})

	err := svc.Withdraw(context.Background(), &commands.WithdrawTrainingContractCommand{TrainingContractId: contract.Id})

	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrInvalidContractState, appErr.Code)
	assert.Equal(t, valueobjects.Active, contract.ContractStatus)
	assert.Empty(t, notif.pushSyncCalls)
}

func TestTrainingContractService_Withdraw_GetUserFails(t *testing.T) {
	svc := &TrainingContractService{
		dashboardCache:      &noopDashboardCache{},
		contractRepo:        &stubContractRepository{},
		currentUserService:  &stubContractCurrentUserService{err: errors.New("not authenticated")},
		notificationService: &mockContractNotificationService{},
		logger:              &contractTestLogger{},
	}

	err := svc.Withdraw(context.Background(), &commands.WithdrawTrainingContractCommand{TrainingContractId: uuid.New()})

	require.Error(t, err)
}

func TestTrainingContractService_Withdraw_ContractNotFound(t *testing.T) {
	notFound := apperrors.NewNotFoundError(apperrors.ErrContractNotFound, "training_contract_not_found")
	svc := &TrainingContractService{
		dashboardCache:      &noopDashboardCache{},
		contractRepo:        &stubContractRepository{err: notFound},
		currentUserService:  &stubContractCurrentUserService{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount}},
		notificationService: &mockContractNotificationService{},
		logger:              &contractTestLogger{},
	}

	err := svc.Withdraw(context.Background(), &commands.WithdrawTrainingContractCommand{TrainingContractId: uuid.New()})

	require.ErrorIs(t, err, notFound)
}

func (n *mockContractNotificationService) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

func (r *stubContractRepository) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepository) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepository) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}

func (r *stubContractRepositoryWithActiveCount) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepositoryWithActiveCount) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *stubContractRepositoryWithActiveCount) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
