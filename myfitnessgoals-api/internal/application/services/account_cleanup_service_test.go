package services

import (
	"context"
	"errors"
	"mime/multipart"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"go.uber.org/zap"
)

// --- Mocks ---

type mockCleanupRepository struct{ mock.Mock }

func (m *mockCleanupRepository) RunInTransaction(ctx context.Context, fn func(ctx context.Context, txRepo repositories.CleanupRepository) error) error {
	return fn(ctx, m)
}

func (m *mockCleanupRepository) GetChatPartnerIDs(ctx context.Context, accountID uuid.UUID, accountType string) (uuid.UUIDs, error) {
	args := m.Called(ctx, accountID, accountType)
	return args.Get(0).(uuid.UUIDs), args.Error(1)
}

func (m *mockCleanupRepository) GetMessageAssetURLsByAccountChats(ctx context.Context, accountID uuid.UUID, accountType string) ([]string, error) {
	args := m.Called(ctx, accountID, accountType)
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockCleanupRepository) GetAccountAssetURLs(ctx context.Context, accountID uuid.UUID) ([]string, error) {
	args := m.Called(ctx, accountID)
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockCleanupRepository) HardDeleteMessagesByAccountChats(ctx context.Context, accountID uuid.UUID, accountType string) (int64, error) {
	args := m.Called(ctx, accountID, accountType)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockCleanupRepository) HardDeleteChatsByAccount(ctx context.Context, accountID uuid.UUID, accountType string) (int64, error) {
	args := m.Called(ctx, accountID, accountType)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockCleanupRepository) HardDeleteAccountAssets(ctx context.Context, accountID uuid.UUID) (int64, error) {
	args := m.Called(ctx, accountID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockCleanupRepository) HardDeleteActivityByAccount(ctx context.Context, accountID uuid.UUID) (int64, error) {
	args := m.Called(ctx, accountID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockCleanupRepository) CancelSubscriptionRecords(ctx context.Context, accountID uuid.UUID) error {
	return m.Called(ctx, accountID).Error(0)
}

func (m *mockCleanupRepository) AnonymizeAccount(ctx context.Context, accountID uuid.UUID, accountType string) error {
	return m.Called(ctx, accountID, accountType).Error(0)
}

type mockSubscriptionRepository struct{ mock.Mock }

func (m *mockSubscriptionRepository) Create(ctx context.Context, sub *entities.Subscription) error {
	return m.Called(ctx, sub).Error(0)
}
func (m *mockSubscriptionRepository) Upsert(ctx context.Context, sub *entities.Subscription) error {
	return m.Called(ctx, sub).Error(0)
}
func (m *mockSubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Subscription, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Subscription), args.Error(1)
}
func (m *mockSubscriptionRepository) GetByStripeSubscriptionID(ctx context.Context, id string) (*entities.Subscription, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Subscription), args.Error(1)
}
func (m *mockSubscriptionRepository) GetByUserID(ctx context.Context, id string) (*entities.Subscription, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Subscription), args.Error(1)
}
func (m *mockSubscriptionRepository) GetLatestActiveByUserID(ctx context.Context, id uuid.UUID) (*entities.Subscription, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Subscription), args.Error(1)
}
func (m *mockSubscriptionRepository) Update(ctx context.Context, sub *entities.Subscription) error {
	return m.Called(ctx, sub).Error(0)
}
func (m *mockSubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockSubscriptionRepository) ListByStatus(ctx context.Context, status entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	args := m.Called(ctx, status)
	return args.Get(0).([]*entities.Subscription), args.Error(1)
}
func (m *mockSubscriptionRepository) ListActiveSubscriptions(ctx context.Context) ([]*entities.Subscription, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*entities.Subscription), args.Error(1)
}
func (m *mockSubscriptionRepository) GetActiveByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}
func (m *mockSubscriptionRepository) GetLatestByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}
func (m *mockSubscriptionRepository) GetSubscriptionStats(_ context.Context) (repositories.SubscriptionStats, error) {
	return repositories.SubscriptionStats{}, nil
}
func (m *mockSubscriptionRepository) ListSubscriptionsForReminder(_ context.Context, _ int) ([]*entities.Subscription, error) {
	return nil, nil
}
func (m *mockSubscriptionRepository) MarkReminderSent(_ context.Context, _ uuid.UUID) error {
	return nil
}

type mockSubscriptionGateway struct{ mock.Mock }

func (m *mockSubscriptionGateway) CreateCheckoutSession(ctx context.Context, customerID, userID, plan string) (string, error) {
	args := m.Called(ctx, customerID, userID, plan)
	return args.String(0), args.Error(1)
}
func (m *mockSubscriptionGateway) CreateTrialCheckoutSession(ctx context.Context, customerID, userID, plan string, trialDays int64) (string, error) {
	args := m.Called(ctx, customerID, userID, plan, trialDays)
	return args.String(0), args.Error(1)
}
func (m *mockSubscriptionGateway) ListPlans(ctx context.Context) ([]gateway.PlanModel, error) {
	args := m.Called(ctx)
	return args.Get(0).([]gateway.PlanModel), args.Error(1)
}
func (m *mockSubscriptionGateway) CancelSubscription(ctx context.Context, stripeSubID string) error {
	return m.Called(ctx, stripeSubID).Error(0)
}

type mockUploadService struct{ mock.Mock }

func (m *mockUploadService) UploadFile(ctx context.Context, file *multipart.FileHeader, folder string) (string, error) {
	args := m.Called(ctx, file, folder)
	return args.String(0), args.Error(1)
}
func (m *mockUploadService) UploadBytes(_ context.Context, _ []byte, _, _, _ string) (string, error) {
	return "", nil
}
func (m *mockUploadService) DeleteFileByURL(ctx context.Context, fileURL string) error {
	return m.Called(ctx, fileURL).Error(0)
}

type mockAccountDeletionRepository struct{ mock.Mock }

func (m *mockAccountDeletionRepository) Create(ctx context.Context, record *entities.AccountDeletionRecord) error {
	return m.Called(ctx, record).Error(0)
}
func (m *mockAccountDeletionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status, failedStep, errorMsg string, completedAt *time.Time) error {
	return m.Called(ctx, id, status, failedStep, errorMsg, completedAt).Error(0)
}
func (m *mockAccountDeletionRepository) GetPaginated(ctx context.Context, page, pageSize int, status, accountType, emailHash string, from, to *time.Time) ([]entities.AccountDeletionRecord, int64, error) {
	args := m.Called(ctx, page, pageSize, status, accountType, emailHash, from, to)
	return args.Get(0).([]entities.AccountDeletionRecord), args.Get(1).(int64), args.Error(2)
}
func (m *mockAccountDeletionRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	args := m.Called(ctx, status)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockAccountDeletionRepository) CountStaleInProgress(ctx context.Context, threshold time.Duration) (int64, error) {
	args := m.Called(ctx, threshold)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockAccountDeletionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func newMockDeletionRepo() *mockAccountDeletionRepository {
	r := new(mockAccountDeletionRepository)
	r.On("Create", mock.Anything, mock.Anything).Return(nil)
	r.On("UpdateStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	return r
}

type mockNotificationService struct{ mock.Mock }

func (m *mockNotificationService) SilentSync(ctx context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	args := m.Called(ctx, accountIds, syncTargets)
	return args.Error(0)
}
func (m *mockNotificationService) PushSync(ctx context.Context, accountIds uuid.UUIDs, title, body string, syncTargets ...string) error {
	args := m.Called(ctx, accountIds, title, body, syncTargets)
	return args.Error(0)
}
func (m *mockNotificationService) PushSyncWithId(ctx context.Context, accountIds uuid.UUIDs, title, body string, id uuid.UUID, syncTarget string) error {
	args := m.Called(ctx, accountIds, title, body, id, syncTarget)
	return args.Error(0)
}
func (m *mockNotificationService) PushSyncWithIdTemplate(ctx context.Context, accountIds uuid.UUIDs, titleKey, bodyKey string, id uuid.UUID, syncTarget string, bodyArgs ...interface{}) error {
	callArgs := []interface{}{ctx, accountIds, titleKey, bodyKey, id, syncTarget}
	callArgs = append(callArgs, bodyArgs...)
	args := m.Called(callArgs...)
	return args.Error(0)
}
func (m *mockNotificationService) PushSyncWithIdFormatted(ctx context.Context, accountIds uuid.UUIDs, title, body, bodyKey string, id uuid.UUID, syncTarget string) error {
	args := m.Called(ctx, accountIds, title, body, bodyKey, id, syncTarget)
	return args.Error(0)
}
func (m *mockNotificationService) LogoutSync(ctx context.Context, accountIds uuid.UUIDs) error {
	args := m.Called(ctx, accountIds)
	return args.Error(0)
}

type testLogger struct{}

func (l *testLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *testLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *testLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *testLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *testLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *testLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *testLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *testLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *testLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Helpers ---

// setupFullCleanupExpectations sets up all cleanup repo mock expectations for a successful transaction.
func setupFullCleanupExpectations(cleanupRepo *mockCleanupRepository, accountID uuid.UUID, accountType string) {
	cleanupRepo.On("GetChatPartnerIDs", mock.Anything, accountID, accountType).
		Return(uuid.UUIDs{uuid.New()}, nil)
	cleanupRepo.On("GetMessageAssetURLsByAccountChats", mock.Anything, accountID, accountType).
		Return([]string{"https://cdn.example.com/msg1.jpg", "https://cdn.example.com/msg2.jpg"}, nil)
	cleanupRepo.On("GetAccountAssetURLs", mock.Anything, accountID).
		Return([]string{"https://cdn.example.com/profile.jpg"}, nil)
	cleanupRepo.On("HardDeleteMessagesByAccountChats", mock.Anything, accountID, accountType).
		Return(int64(5), nil)
	cleanupRepo.On("HardDeleteChatsByAccount", mock.Anything, accountID, accountType).
		Return(int64(2), nil)
	cleanupRepo.On("HardDeleteAccountAssets", mock.Anything, accountID).
		Return(int64(1), nil)
	cleanupRepo.On("HardDeleteActivityByAccount", mock.Anything, accountID).
		Return(int64(0), nil)
	cleanupRepo.On("CancelSubscriptionRecords", mock.Anything, accountID).
		Return(nil)
	cleanupRepo.On("AnonymizeAccount", mock.Anything, accountID, accountType).
		Return(nil)
}

// --- Tests ---

func TestAccountCleanupService_CleanupAccount(t *testing.T) {
	accountID := uuid.New()
	stripeSubID := "sub_test123"
	activeSub := &entities.Subscription{
		ID:                   uuid.New(),
		UserID:               accountID,
		StripeSubscriptionID: stripeSubID,
		Status:               entities.SubscriptionStatusActive,
	}

	t.Run("client with subscription + messages + assets → full cleanup", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).Return(activeSub, nil)
		subGw.On("CancelSubscription", mock.Anything, stripeSubID).Return(nil)
		setupFullCleanupExpectations(cleanupRepo, accountID, entities.ClientAccount)
		uploadSvc.On("DeleteFileByURL", mock.Anything, "https://cdn.example.com/msg1.jpg").Return(nil)
		uploadSvc.On("DeleteFileByURL", mock.Anything, "https://cdn.example.com/msg2.jpg").Return(nil)
		uploadSvc.On("DeleteFileByURL", mock.Anything, "https://cdn.example.com/profile.jpg").Return(nil)

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		notifSvc.On("SilentSync", mock.Anything, mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.ClientAccount, "user@example.com")

		assert.NoError(t, err)
		subRepo.AssertExpectations(t)
		subGw.AssertExpectations(t)
		cleanupRepo.AssertExpectations(t)
		uploadSvc.AssertExpectations(t)
	})

	t.Run("trainer with no subscription → skip Stripe, still clean DB + S3", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).Return(nil, nil)
		setupFullCleanupExpectations(cleanupRepo, accountID, entities.TrainerAccount)
		uploadSvc.On("DeleteFileByURL", mock.Anything, mock.Anything).Return(nil)

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		notifSvc.On("SilentSync", mock.Anything, mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.TrainerAccount, "trainer@example.com")

		assert.NoError(t, err)
		subGw.AssertNotCalled(t, "CancelSubscription", mock.Anything, mock.Anything)
		cleanupRepo.AssertExpectations(t)
	})

	t.Run("Stripe cancel failure → abort, no DB changes", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).Return(activeSub, nil)
		subGw.On("CancelSubscription", mock.Anything, stripeSubID).Return(errors.New("stripe API error"))

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.ClientAccount, "user@example.com")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cancel Stripe subscription")
		cleanupRepo.AssertNotCalled(t, "GetMessageAssetURLsByAccountChats", mock.Anything, mock.Anything, mock.Anything)
		cleanupRepo.AssertNotCalled(t, "AnonymizeAccount", mock.Anything, mock.Anything, mock.Anything)
		uploadSvc.AssertNotCalled(t, "DeleteFileByURL", mock.Anything, mock.Anything)
	})

	t.Run("DB failure → rollback, no S3 deletions", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).Return(nil, nil)
		cleanupRepo.On("GetChatPartnerIDs", mock.Anything, accountID, entities.ClientAccount).
			Return(uuid.UUIDs{}, nil)
		cleanupRepo.On("GetMessageAssetURLsByAccountChats", mock.Anything, accountID, entities.ClientAccount).
			Return([]string{"https://cdn.example.com/msg1.jpg"}, nil)
		cleanupRepo.On("GetAccountAssetURLs", mock.Anything, accountID).
			Return([]string{}, nil)
		cleanupRepo.On("HardDeleteMessagesByAccountChats", mock.Anything, accountID, entities.ClientAccount).
			Return(int64(0), errors.New("FK constraint violation"))

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.ClientAccount, "user@example.com")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "transaction failed")
		uploadSvc.AssertNotCalled(t, "DeleteFileByURL", mock.Anything, mock.Anything)
	})

	t.Run("S3 failure → success response (best-effort)", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).Return(nil, nil)
		setupFullCleanupExpectations(cleanupRepo, accountID, entities.ClientAccount)
		uploadSvc.On("DeleteFileByURL", mock.Anything, mock.Anything).Return(errors.New("S3 timeout"))

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		notifSvc.On("SilentSync", mock.Anything, mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.ClientAccount, "user@example.com")

		assert.NoError(t, err)
		uploadSvc.AssertNumberOfCalls(t, "DeleteFileByURL", 3)
	})

	t.Run("subscription lookup failure → abort", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).
			Return(nil, errors.New("db connection lost"))

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.ClientAccount, "user@example.com")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lookup subscription")
		cleanupRepo.AssertNotCalled(t, "AnonymizeAccount", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("no messages or assets → cleanup still succeeds", func(t *testing.T) {
		cleanupRepo := new(mockCleanupRepository)
		subRepo := new(mockSubscriptionRepository)
		subGw := new(mockSubscriptionGateway)
		uploadSvc := new(mockUploadService)

		subRepo.On("GetLatestActiveByUserID", mock.Anything, accountID).Return(nil, nil)
		cleanupRepo.On("GetChatPartnerIDs", mock.Anything, accountID, entities.ClientAccount).
			Return(uuid.UUIDs{}, nil)
		cleanupRepo.On("GetMessageAssetURLsByAccountChats", mock.Anything, accountID, entities.ClientAccount).
			Return([]string{}, nil)
		cleanupRepo.On("GetAccountAssetURLs", mock.Anything, accountID).
			Return([]string{}, nil)
		cleanupRepo.On("HardDeleteMessagesByAccountChats", mock.Anything, accountID, entities.ClientAccount).
			Return(int64(0), nil)
		cleanupRepo.On("HardDeleteChatsByAccount", mock.Anything, accountID, entities.ClientAccount).
			Return(int64(0), nil)
		cleanupRepo.On("HardDeleteAccountAssets", mock.Anything, accountID).
			Return(int64(0), nil)
		cleanupRepo.On("HardDeleteActivityByAccount", mock.Anything, accountID).
			Return(int64(0), nil)
		cleanupRepo.On("CancelSubscriptionRecords", mock.Anything, accountID).
			Return(nil)
		cleanupRepo.On("AnonymizeAccount", mock.Anything, accountID, entities.ClientAccount).
			Return(nil)

		notifSvc := new(mockNotificationService)
		notifSvc.On("LogoutSync", mock.Anything, mock.Anything).Return(nil)
		svc := NewAccountCleanupService(cleanupRepo, subRepo, newMockDeletionRepo(), subGw, uploadSvc, notifSvc, &testLogger{})
		err := svc.CleanupAccount(context.Background(), accountID, entities.ClientAccount, "user@example.com")

		assert.NoError(t, err)
		uploadSvc.AssertNotCalled(t, "DeleteFileByURL", mock.Anything, mock.Anything)
	})
}

func (m *mockNotificationService) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *mockNotificationService) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
