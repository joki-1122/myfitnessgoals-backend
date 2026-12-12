package services

import (
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	appinterfaces "myfitnessgoals-api/internal/application/interfaces"
	shared "myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/email"
	"myfitnessgoals-api/internal/infrastructure/logging"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"
)

// accountServiceTestLogger implements logging.UnifiedLogger for account service testing
type accountServiceTestLogger struct{}

func (l *accountServiceTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *accountServiceTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *accountServiceTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *accountServiceTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *accountServiceTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *accountServiceTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *accountServiceTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *accountServiceTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *accountServiceTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// Mock implementations for account service testing

type accountServiceMockAccountRepository struct {
	accountByEmail         *entities.Account
	accountByID            *entities.Account
	accountAsset           *entities.AccountAsset
	createError            error
	getByEmailError        error
	getByIDError           error
	updateError            error
	createAssetError       error
	getAssetByIDError      error
	deleteAssetByIDError   error
	getAssetByTypeError    error
	anonymizeAccountError  error
	updateCalled           bool
	updateLastActiveCalled bool
	lastActiveID           uuid.UUID
	deleteAssetCalled      bool
	createAssetCalled      bool
	getAssetByTypeCalled   bool
	anonymizeAccountCalled bool
	accountToReturn        *entities.Account
	lastLookupEmail        string
}

func (m *accountServiceMockAccountRepository) Create(_ context.Context, _ *entities.Account) error {
	return m.createError
}

func (m *accountServiceMockAccountRepository) GetAccountByEmail(_ context.Context, emailAddress string) (*entities.Account, error) {
	m.lastLookupEmail = emailAddress
	return m.accountByEmail, m.getByEmailError
}

func (m *accountServiceMockAccountRepository) Update(_ context.Context, account *entities.Account) error {
	m.updateCalled = true
	m.accountToReturn = account
	return m.updateError
}

func (m *accountServiceMockAccountRepository) UpdateLastActiveAt(_ context.Context, id uuid.UUID, _ time.Time) error {
	m.updateLastActiveCalled = true
	m.lastActiveID = id
	return nil
}

func (m *accountServiceMockAccountRepository) GetAccountById(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return m.accountByID, m.getByIDError
}

func (m *accountServiceMockAccountRepository) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (m *accountServiceMockAccountRepository) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	m.createAssetCalled = true
	return m.createAssetError
}

func (m *accountServiceMockAccountRepository) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return m.accountAsset, m.getAssetByIDError
}

func (m *accountServiceMockAccountRepository) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	m.deleteAssetCalled = true
	return m.deleteAssetByIDError
}

func (m *accountServiceMockAccountRepository) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	m.getAssetByTypeCalled = true
	return m.accountAsset, m.getAssetByTypeError
}

func (m *accountServiceMockAccountRepository) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return m.accountByID, m.getByIDError
}

func (m *accountServiceMockAccountRepository) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (m *accountServiceMockAccountRepository) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (m *accountServiceMockAccountRepository) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (m *accountServiceMockAccountRepository) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (m *accountServiceMockAccountRepository) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	m.anonymizeAccountCalled = true
	return m.anonymizeAccountError
}

func (m *accountServiceMockAccountRepository) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *accountServiceMockAccountRepository) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *accountServiceMockAccountRepository) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type accountServiceMockSubscriptionRepository struct {
	latestActiveSubscription *entities.Subscription
	getLatestActiveError     error
}

func (m *accountServiceMockSubscriptionRepository) Create(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (m *accountServiceMockSubscriptionRepository) Upsert(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (m *accountServiceMockSubscriptionRepository) GetByID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) GetByStripeSubscriptionID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) GetByUserID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) GetLatestActiveByUserID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return m.latestActiveSubscription, m.getLatestActiveError
}

func (m *accountServiceMockSubscriptionRepository) Update(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (m *accountServiceMockSubscriptionRepository) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *accountServiceMockSubscriptionRepository) ListByStatus(_ context.Context, _ entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) ListActiveSubscriptions(_ context.Context) ([]*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) GetActiveByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) GetLatestByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) GetSubscriptionStats(_ context.Context) (repositories.SubscriptionStats, error) {
	return repositories.SubscriptionStats{}, nil
}

func (m *accountServiceMockSubscriptionRepository) ListSubscriptionsForReminder(_ context.Context, _ int) ([]*entities.Subscription, error) {
	return nil, nil
}

func (m *accountServiceMockSubscriptionRepository) MarkReminderSent(_ context.Context, _ uuid.UUID) error {
	return nil
}

type accountServiceMockCurrentUserService struct {
	currentUser *shared.CurrentUser
	getError    error
}

func (m *accountServiceMockCurrentUserService) Get(_ context.Context) (*shared.CurrentUser, error) {
	return m.currentUser, m.getError
}

func (m *accountServiceMockCurrentUserService) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return nil, nil
}

func (m *accountServiceMockCurrentUserService) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type accountServiceMockEmailSender struct {
	sendError error
	sent      bool
}

func (m *accountServiceMockEmailSender) SendResetPassword(_ context.Context, _, _ string) error {
	m.sent = true
	return m.sendError
}

func (m *accountServiceMockEmailSender) SendRegisterEmail(_ context.Context, _, _, _ string) error {
	return nil
}

type accountServiceMockCacheClient struct {
	data         map[string]string
	getError     error
	setError     error
	removeError  error
	getCalled    bool
	setCalled    bool
	removeCalled bool
	setKey       string
	setValue     []byte
	removeKey    string
}

func newAccountServiceMockCacheClient() *accountServiceMockCacheClient {
	return &accountServiceMockCacheClient{
		data: make(map[string]string),
	}
}

func (m *accountServiceMockCacheClient) Get(_ context.Context, key string) (string, error) {
	m.getCalled = true
	if m.getError != nil {
		return "", m.getError
	}
	return m.data[key], nil
}

func (m *accountServiceMockCacheClient) Set(_ context.Context, key string, value any, _ time.Duration) error {
	m.setCalled = true
	m.setKey = key
	// Convert value to []byte for storage
	var bytesValue []byte
	switch v := value.(type) {
	case []byte:
		bytesValue = v
	case string:
		bytesValue = []byte(v)
	}
	m.setValue = bytesValue
	if m.setError != nil {
		return m.setError
	}
	m.data[key] = string(bytesValue)
	return nil
}

func (m *accountServiceMockCacheClient) Remove(_ context.Context, key string) error {
	m.removeCalled = true
	m.removeKey = key
	if m.removeError != nil {
		return m.removeError
	}
	delete(m.data, key)
	return nil
}

type accountServiceMockUploadService struct {
	uploadError  error
	deleteError  error
	uploadedURL  string
	deletedURL   string
	uploadCalled bool
	deleteCalled bool
}

func (m *accountServiceMockUploadService) UploadFile(_ context.Context, _ *multipart.FileHeader, _ string) (string, error) {
	m.uploadCalled = true
	if m.uploadError != nil {
		return "", m.uploadError
	}
	return m.uploadedURL, nil
}

func (m *accountServiceMockUploadService) UploadBytes(_ context.Context, _ []byte, _, _, _ string) (string, error) {
	return "", nil
}

func (m *accountServiceMockUploadService) DeleteFileByURL(_ context.Context, url string) error {
	m.deleteCalled = true
	m.deletedURL = url
	if m.deleteError != nil {
		return m.deleteError
	}
	return nil
}

type accountServiceMockAccountCleanupService struct {
	cleanupError error
	called       bool
	accountID    uuid.UUID
	accountType  string
	email        string
}

func (m *accountServiceMockAccountCleanupService) CleanupAccount(_ context.Context, accountID uuid.UUID, accountType, emailAddr string) error {
	m.called = true
	m.accountID = accountID
	m.accountType = accountType
	m.email = emailAddr
	return m.cleanupError
}

// Helper functions

func newAccountServiceTestAccount(t *testing.T, emailAddr, password, accountType string) *entities.Account {
	t.Helper()
	acc, err := entities.NewAccount(emailAddr, password, accountType, "US", uuid.New(), true, true)
	require.NoError(t, err)
	return acc
}

func newAccountServiceVerifiedTestAccount(t *testing.T, emailAddr, accountType string) *entities.Account {
	t.Helper()
	acc := newAccountServiceTestAccount(t, emailAddr, fakePw("Strong"), accountType)
	acc.IsEmailConfirmed = true
	return acc
}

func newAccountServiceTestAuthService(accountRepo repositories.AccountRepository, subRepo repositories.SubscriptionRepository, currentUserService appinterfaces.CurrentUserService, emailSender email.Sender, cacheClient cache.Client, uploadSvc objectstorage.UploadService, cleanupSvc appinterfaces.AccountCleanupService) *AuthService {
	return &AuthService{
		accountRepo:        accountRepo,
		subscriptionRepo:   subRepo,
		currentUserService: currentUserService,
		emailSender:        emailSender,
		cacheClient:        cacheClient,
		uploadSvc:          uploadSvc,
		cleanupSvc:         cleanupSvc,
		logger:             &accountServiceTestLogger{},
	}
}

// Login Tests

func TestAuthService_Login_Success(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	tests := []struct {
		name        string
		account     *entities.Account
		email       string
		password    string
		wantErr     bool
		errCode     string
		description string
		useRepoErr  bool
	}{
		{
			name:        "verified client login succeeds",
			account:     newAccountServiceVerifiedTestAccount(t, "client@example.com", entities.ClientAccount),
			email:       "client@example.com",
			password:    fakePw("Strong"),
			wantErr:     false,
			description: "Client with verified email should successfully login",
		},
		{
			name:        "verified trainer login succeeds",
			account:     newAccountServiceVerifiedTestAccount(t, "trainer@example.com", entities.TrainerAccount),
			email:       "trainer@example.com",
			password:    fakePw("Strong"),
			wantErr:     false,
			description: "Trainer with verified email should successfully login",
		},
		{
			// #355: users get in before confirming their email.
			name:        "unverified email still logs in",
			account:     newAccountServiceTestAccount(t, "unverified@example.com", fakePw("Strong"), entities.ClientAccount),
			email:       "unverified@example.com",
			password:    fakePw("Strong"),
			wantErr:     false,
			description: "Account with unverified email logs in and is told to confirm later",
		},
		{
			name:        "wrong password fails",
			account:     newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount),
			email:       "user@example.com",
			password:    fakePw("Bad"),
			wantErr:     true,
			errCode:     apperrors.ErrInvalidCredentials,
			description: "Wrong password should fail login",
		},
		{
			name:        "account not found fails",
			account:     nil,
			email:       "nonexistent@example.com",
			password:    fakePw("Strong"),
			wantErr:     true,
			errCode:     apperrors.ErrInvalidCredentials,
			description: "Non-existent account should fail with generic error",
			useRepoErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{
				accountByEmail:  tt.account,
				getByEmailError: nil,
			}
			if tt.useRepoErr {
				accountRepo.getByEmailError = errors.New("not found")
			}
			svc := newAccountServiceTestAuthService(accountRepo, &accountServiceMockSubscriptionRepository{}, nil, nil, nil, nil, nil)

			result, err := svc.Login(context.Background(), &commands.LoginCommand{
				Email:    tt.email,
				Password: tt.password,
			})

			if tt.wantErr {
				assert.Error(t, err)
				var appErr *apperrors.AppError
				assert.True(t, errors.As(err, &appErr))
				assert.Equal(t, tt.errCode, appErr.Code)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.AuthToken)
				assert.NotEmpty(t, result.RefreshToken)
				assert.Equal(t, tt.account.Type, result.AccountType)
				// A successful login records activity immediately.
				assert.True(t, accountRepo.updateLastActiveCalled, "login should touch last_active_at")
				assert.Equal(t, tt.account.Id, accountRepo.lastActiveID)
			}
		})
	}
}

func TestAuthService_Login_EmailNormalization(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	account := newAccountServiceVerifiedTestAccount(t, "test@example.com", entities.ClientAccount)

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{
			name:     "lowercase email",
			email:    "test@example.com",
			password: fakePw("Strong"),
			wantErr:  false,
		},
		{
			name:     "uppercase email",
			email:    "TEST@EXAMPLE.COM",
			password: fakePw("Strong"),
			wantErr:  false,
		},
		{
			name:     "mixed case email",
			email:    "TeSt@ExAmPlE.cOm",
			password: fakePw("Strong"),
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{
				accountByEmail:  account,
				getByEmailError: nil,
			}
			svc := newAccountServiceTestAuthService(accountRepo, &accountServiceMockSubscriptionRepository{}, nil, nil, nil, nil, nil)

			result, err := svc.Login(context.Background(), &commands.LoginCommand{
				Email:    tt.email,
				Password: tt.password,
			})

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.NotEmpty(t, result.AuthToken)
				assert.Equal(t, "test@example.com", accountRepo.lastLookupEmail)
			}
		})
	}
}

// ForgotPassword Tests

func TestAuthService_ForgotPassword(t *testing.T) {
	tests := []struct {
		name        string
		account     *entities.Account
		email       string
		setupCache  func(*accountServiceMockCacheClient)
		setupEmail  func(*accountServiceMockEmailSender)
		wantErr     bool
		description string
	}{
		{
			name:    "existing account receives reset email",
			account: newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount),
			email:   "user@example.com",
			setupCache: func(m *accountServiceMockCacheClient) {
				// No special setup needed
			},
			setupEmail: func(m *accountServiceMockEmailSender) {
				m.sendError = nil
			},
			wantErr:     false,
			description: "Existing account should receive password reset email",
		},
		{
			name:        "non-existent account returns success for security",
			account:     nil,
			email:       "nonexistent@example.com",
			setupCache:  func(m *accountServiceMockCacheClient) {},
			setupEmail:  func(m *accountServiceMockEmailSender) {},
			wantErr:     false,
			description: "Non-existent account should return success to prevent email enumeration",
		},
		{
			name:    "cache error fails the operation",
			account: newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount),
			email:   "user@example.com",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.setError = errors.New("cache error")
			},
			setupEmail:  func(m *accountServiceMockEmailSender) {},
			wantErr:     true,
			description: "Cache error should cause the operation to fail",
		},
		{
			name:    "email error fails the operation",
			account: newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount),
			email:   "user@example.com",
			setupCache: func(m *accountServiceMockCacheClient) {
				// No error
			},
			setupEmail: func(m *accountServiceMockEmailSender) {
				m.sendError = errors.New("email error")
			},
			wantErr:     true,
			description: "Email sending error should cause the operation to fail",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cacheClient := newAccountServiceMockCacheClient()
			emailSender := &accountServiceMockEmailSender{}

			tt.setupCache(cacheClient)
			tt.setupEmail(emailSender)

			accountRepo := &accountServiceMockAccountRepository{
				accountByEmail: tt.account,
			}
			svc := newAccountServiceTestAuthService(accountRepo, nil, nil, emailSender, cacheClient, nil, nil)

			err := svc.ForgotPassword(context.Background(), &commands.ForgotPasswordCommand{
				Email: tt.email,
			})

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAuthService_ForgotPassword_EmailNormalization(t *testing.T) {
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	cacheClient := newAccountServiceMockCacheClient()
	emailSender := &accountServiceMockEmailSender{}
	accountRepo := &accountServiceMockAccountRepository{
		accountByEmail: account,
	}
	svc := newAccountServiceTestAuthService(accountRepo, nil, nil, emailSender, cacheClient, nil, nil)

	err := svc.ForgotPassword(context.Background(), &commands.ForgotPasswordCommand{
		Email: " User@Example.com ",
	})

	require.NoError(t, err)
	assert.Equal(t, "user@example.com", accountRepo.lastLookupEmail)
	assert.True(t, emailSender.sent)
}

func TestAuthService_ForgotPassword_TokenStoredInCache(t *testing.T) {
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	cacheClient := newAccountServiceMockCacheClient()
	emailSender := &accountServiceMockEmailSender{}

	accountRepo := &accountServiceMockAccountRepository{
		accountByEmail: account,
	}
	svc := newAccountServiceTestAuthService(accountRepo, nil, nil, emailSender, cacheClient, nil, nil)

	err := svc.ForgotPassword(context.Background(), &commands.ForgotPasswordCommand{
		Email: "user@example.com",
	})

	require.NoError(t, err)
	assert.True(t, cacheClient.setCalled)

	var resetToken ResetToken
	err = json.Unmarshal(cacheClient.setValue, &resetToken)
	require.NoError(t, err)
	assert.Equal(t, account.Id, resetToken.AccountId)
	assert.NotEmpty(t, resetToken.Token)
	assert.True(t, emailSender.sent)
}

// ResetPassword Tests

func TestAuthService_ResetPassword(t *testing.T) {
	validToken := "valid-reset-token"
	accountID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	account.Id = accountID

	resetTokenData := ResetToken{
		Token:     validToken,
		AccountId: accountID,
	}
	tokenJSON, _ := json.Marshal(resetTokenData)

	tests := []struct {
		name        string
		setupCache  func(*accountServiceMockCacheClient)
		setupRepo   func(*accountServiceMockAccountRepository)
		newPassword string
		wantErr     bool
		errCode     string
		description string
	}{
		{
			name: "valid token resets password",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.data[validToken] = string(tokenJSON)
			},
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			newPassword: fakePw("NewOne"),
			wantErr:     false,
			description: "Valid token should successfully reset password",
		},
		{
			name: "invalid token fails",
			setupCache: func(m *accountServiceMockCacheClient) {
				// Token not in cache
			},
			setupRepo:   func(r *accountServiceMockAccountRepository) {},
			newPassword: fakePw("NewOne"),
			wantErr:     true,
			errCode:     apperrors.ErrInvalidRequestFormat,
			description: "Invalid token should fail with validation error",
		},
		{
			name: "expired token fails",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.getError = errors.New("cache error")
			},
			setupRepo:   func(r *accountServiceMockAccountRepository) {},
			newPassword: fakePw("NewOne"),
			wantErr:     true,
			errCode:     apperrors.ErrInvalidRequestFormat,
			description: "Expired token should fail with validation error",
		},
		{
			name: "malformed token fails",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.data[validToken] = "invalid-json"
			},
			setupRepo:   func(r *accountServiceMockAccountRepository) {},
			newPassword: fakePw("NewOne"),
			wantErr:     true,
			errCode:     apperrors.ErrInvalidRequestFormat,
			description: "Malformed token should fail with validation error",
		},
		{
			name: "weak password fails",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.data[validToken] = string(tokenJSON)
			},
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			newPassword: "weak",
			wantErr:     true,
			description: "Weak password should fail validation",
		},
		{
			name: "account not found fails",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.data[validToken] = string(tokenJSON)
			},
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = nil
				r.getByIDError = errors.New("not found")
			},
			newPassword: fakePw("NewOne"),
			wantErr:     true,
			description: "Non-existent account should fail",
		},
		{
			name: "update error fails",
			setupCache: func(m *accountServiceMockCacheClient) {
				m.data[validToken] = string(tokenJSON)
			},
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
				r.updateError = errors.New("update failed")
			},
			newPassword: fakePw("NewOne"),
			wantErr:     true,
			description: "Update error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cacheClient := newAccountServiceMockCacheClient()
			accountRepo := &accountServiceMockAccountRepository{}

			tt.setupCache(cacheClient)
			tt.setupRepo(accountRepo)

			svc := newAccountServiceTestAuthService(accountRepo, nil, nil, nil, cacheClient, nil, nil)

			err := svc.ResetPassword(context.Background(), &commands.ResetPasswordCommand{
				ResetToken:  validToken,
				NewPassword: tt.newPassword,
			})

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCode != "" {
					var appErr *apperrors.AppError
					assert.True(t, errors.As(err, &appErr))
					assert.Equal(t, tt.errCode, appErr.Code)
				}
			} else {
				assert.NoError(t, err)
				assert.True(t, cacheClient.removeCalled)
				assert.Equal(t, validToken, cacheClient.removeKey)
				assert.True(t, accountRepo.updateCalled)
			}
		})
	}
}

func TestAuthService_ResetPassword_TokenInvalidatedAfterUse(t *testing.T) {
	validToken := "valid-reset-token"
	accountID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	account.Id = accountID

	resetTokenData := ResetToken{
		Token:     validToken,
		AccountId: accountID,
	}
	tokenJSON, _ := json.Marshal(resetTokenData)

	cacheClient := newAccountServiceMockCacheClient()
	cacheClient.data[validToken] = string(tokenJSON)

	accountRepo := &accountServiceMockAccountRepository{
		accountByID: account,
	}
	svc := newAccountServiceTestAuthService(accountRepo, nil, nil, nil, cacheClient, nil, nil)

	err := svc.ResetPassword(context.Background(), &commands.ResetPasswordCommand{
		ResetToken:  validToken,
		NewPassword: fakePw("NewOne"),
	})

	require.NoError(t, err)
	assert.True(t, cacheClient.removeCalled)
	assert.Equal(t, validToken, cacheClient.removeKey)

	// Verify token is removed from cache
	value, _ := cacheClient.Get(context.Background(), validToken)
	assert.Empty(t, value) // Cache returns empty string for missing keys
	assert.Empty(t, cacheClient.data[validToken])
}

// ChangePassword Tests

func TestAuthService_ChangePassword(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	account.Id = userID

	currentUser := &shared.CurrentUser{
		Id:    userID,
		Type:  entities.ClientAccount,
		Email: "user@example.com",
	}

	tests := []struct {
		name        string
		setupRepo   func(*accountServiceMockAccountRepository)
		oldPassword string
		newPassword string
		wantErr     bool
		errCode     string
		description string
	}{
		{
			name: "valid password change succeeds",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			oldPassword: fakePw("Strong"),
			newPassword: fakePw("NewTwo"),
			wantErr:     false,
			description: "Valid password change should succeed",
		},
		{
			name: "wrong old password fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			oldPassword: fakePw("Bad"),
			newPassword: fakePw("NewTwo"),
			wantErr:     true,
			errCode:     apperrors.ErrInvalidCredentials,
			description: "Wrong old password should fail",
		},
		{
			name: "weak new password fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			oldPassword: fakePw("Strong"),
			newPassword: "weak",
			wantErr:     true,
			description: "Weak new password should fail validation",
		},
		{
			name: "account not found fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = nil
				r.getByIDError = errors.New("not found")
			},
			oldPassword: fakePw("Strong"),
			newPassword: fakePw("NewTwo"),
			wantErr:     true,
			description: "Non-existent account should fail",
		},
		{
			name: "update error fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
				r.updateError = errors.New("update failed")
			},
			oldPassword: fakePw("Strong"),
			newPassword: fakePw("NewTwo"),
			wantErr:     true,
			description: "Update error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{}
			tt.setupRepo(accountRepo)

			currentUserService := &accountServiceMockCurrentUserService{
				currentUser: currentUser,
			}

			svc := newAccountServiceTestAuthService(accountRepo, nil, currentUserService, nil, nil, nil, nil)

			err := svc.ChangePassword(context.Background(), &commands.UpdatePasswordCommand{
				OldPassword: tt.oldPassword,
				NewPassword: tt.newPassword,
			})

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCode != "" {
					var appErr *apperrors.AppError
					assert.True(t, errors.As(err, &appErr))
					assert.Equal(t, tt.errCode, appErr.Code)
				}
			} else {
				assert.NoError(t, err)
				assert.True(t, accountRepo.updateCalled)
			}
		})
	}
}

func TestAuthService_ChangePassword_UserNotAuthenticated(t *testing.T) {
	accountRepo := &accountServiceMockAccountRepository{}
	currentUserService := &accountServiceMockCurrentUserService{
		getError: errors.New("not authenticated"),
	}

	svc := newAccountServiceTestAuthService(accountRepo, nil, currentUserService, nil, nil, nil, nil)

	err := svc.ChangePassword(context.Background(), &commands.UpdatePasswordCommand{
		OldPassword: fakePw("Strong"),
		NewPassword: fakePw("NewTwo"),
	})

	assert.Error(t, err)
}

// RegisterFcmToken Tests

func TestAuthService_RegisterFcmToken(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	account.Id = userID

	currentUser := &shared.CurrentUser{
		Id:    userID,
		Type:  entities.ClientAccount,
		Email: "user@example.com",
	}

	tests := []struct {
		name                string
		fcmToken            string
		deviceLanguage      string
		setupRepo           func(*accountServiceMockAccountRepository)
		userUnauthenticated bool
		wantErr             bool
		description         string
	}{
		{
			name:           "register FCM token with English succeeds",
			fcmToken:       "test-fcm-token",
			deviceLanguage: "en",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			wantErr:     false,
			description: "Registering FCM token with English should succeed",
		},
		{
			name:           "register FCM token with Croatian succeeds",
			fcmToken:       "test-fcm-token",
			deviceLanguage: "hr",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			wantErr:     false,
			description: "Registering FCM token with Croatian should succeed",
		},
		{
			name:           "invalid device language defaults to English",
			fcmToken:       "test-fcm-token",
			deviceLanguage: "fr",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			wantErr:     false,
			description: "Invalid device language should default to English",
		},
		{
			name:                "user not authenticated fails",
			fcmToken:            "test-fcm-token",
			deviceLanguage:      "en",
			setupRepo:           func(r *accountServiceMockAccountRepository) {},
			userUnauthenticated: true,
			wantErr:             true,
			description:         "Unauthenticated user should fail",
		},
		{
			name:           "account not found fails",
			fcmToken:       "test-fcm-token",
			deviceLanguage: "en",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = nil
				r.getByIDError = errors.New("not found")
			},
			wantErr:     true,
			description: "Non-existent account should fail",
		},
		{
			name:           "update error fails",
			fcmToken:       "test-fcm-token",
			deviceLanguage: "en",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
				r.updateError = errors.New("update failed")
			},
			wantErr:     true,
			description: "Update error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{}
			tt.setupRepo(accountRepo)

			currentUserService := &accountServiceMockCurrentUserService{
				currentUser: currentUser,
			}

			svc := newAccountServiceTestAuthService(accountRepo, nil, currentUserService, nil, nil, nil, nil)

			var err error
			if tt.userUnauthenticated {
				currentUserService.getError = errors.New("not authenticated")
			}

			err = svc.RegisterFcmToken(context.Background(), &commands.RegisterFcmTokenCommand{
				FcmToken:       tt.fcmToken,
				DeviceLanguage: tt.deviceLanguage,
			})

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, accountRepo.updateCalled)
				assert.NotNil(t, accountRepo.accountToReturn.FcmToken)
				assert.Equal(t, tt.fcmToken, *accountRepo.accountToReturn.FcmToken)

				// Check device language is set correctly
				expectedLang := tt.deviceLanguage
				if tt.deviceLanguage != "en" && tt.deviceLanguage != "hr" {
					expectedLang = "en"
				}
				assert.Equal(t, expectedLang, accountRepo.accountToReturn.DeviceLanguage)
			}
		})
	}
}

// UnregisterFcmToken Tests

func TestAuthService_UnregisterFcmToken(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	account := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	account.Id = userID

	currentUser := &shared.CurrentUser{
		Id:    userID,
		Type:  entities.ClientAccount,
		Email: "user@example.com",
	}

	tests := []struct {
		name                string
		setupRepo           func(*accountServiceMockAccountRepository)
		userUnauthenticated bool
		wantErr             bool
		description         string
	}{
		{
			name: "unregister FCM token succeeds",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
			},
			wantErr:     false,
			description: "Unregistering FCM token should succeed",
		},
		{
			name:                "user not authenticated fails",
			setupRepo:           func(r *accountServiceMockAccountRepository) {},
			userUnauthenticated: true,
			wantErr:             true,
			description:         "Unauthenticated user should fail",
		},
		{
			name: "account not found fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = nil
				r.getByIDError = errors.New("not found")
			},
			wantErr:     true,
			description: "Non-existent account should fail",
		},
		{
			name: "update error fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountByID = account
				r.updateError = errors.New("update failed")
			},
			wantErr:     true,
			description: "Update error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{}
			tt.setupRepo(accountRepo)

			currentUserService := &accountServiceMockCurrentUserService{
				currentUser: currentUser,
			}

			svc := newAccountServiceTestAuthService(accountRepo, nil, currentUserService, nil, nil, nil, nil)

			var err error
			if tt.userUnauthenticated {
				currentUserService.getError = errors.New("not authenticated")
			}

			err = svc.UnregisterFcmToken(context.Background())

			switch {
			case tt.wantErr:
				assert.Error(t, err)
			default:
				assert.NoError(t, err)
				assert.True(t, accountRepo.updateCalled)
				if accountRepo.accountToReturn != nil {
					assert.Nil(t, accountRepo.accountToReturn.FcmToken)
					assert.Nil(t, accountRepo.accountToReturn.FcmTokenTime)
				}
			}
		})
	}
}

// UploadAsset Tests

func TestAuthService_UploadAsset(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	currentUser := &shared.CurrentUser{
		Id:    userID,
		Type:  entities.ClientAccount,
		Email: "user@example.com",
	}

	tests := []struct {
		name                string
		assetType           string
		fileExtension       string
		setupRepo           func(*accountServiceMockAccountRepository)
		setupUpload         func(*accountServiceMockUploadService, string)
		userUnauthenticated bool
		wantErr             bool
		errCode             string
		expectOldDeleted    bool
		description         string
	}{
		{
			name:          "upload profile image succeeds",
			assetType:     string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension: ".jpg",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = nil
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadedURL = "https://example.com/uploaded" + ext
			},
			wantErr:     false,
			description: "Uploading valid profile image should succeed",
		},
		{
			name:          "upload replaces existing profile image",
			assetType:     string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension: ".png",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = &entities.AccountAsset{
					Id:   uuid.New(),
					Url:  "https://example.com/old.jpg",
					Type: valueobjects.AccountAssetTypeProfileImage,
				}
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadedURL = "https://example.com/uploaded" + ext
			},
			wantErr:          false,
			expectOldDeleted: true,
			description:      "Uploading new profile image should delete old one",
		},
		{
			name:          "upload cover image succeeds",
			assetType:     string(valueobjects.AccountAssetTypeCoverImage),
			fileExtension: ".jpg",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = nil
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadedURL = "https://example.com/uploaded" + ext
			},
			wantErr:     false,
			description: "Uploading valid cover image should succeed",
		},
		{
			name:          "upload replaces existing cover image",
			assetType:     string(valueobjects.AccountAssetTypeCoverImage),
			fileExtension: ".png",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = &entities.AccountAsset{
					Id:   uuid.New(),
					Url:  "https://example.com/old-cover.jpg",
					Type: valueobjects.AccountAssetTypeCoverImage,
				}
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadedURL = "https://example.com/uploaded" + ext
			},
			wantErr:          false,
			expectOldDeleted: true,
			description:      "Uploading new cover image should delete old one",
		},
		{
			name:          "invalid cover image file type fails",
			assetType:     string(valueobjects.AccountAssetTypeCoverImage),
			fileExtension: ".pdf",
			setupRepo:     func(r *accountServiceMockAccountRepository) {},
			setupUpload:   func(u *accountServiceMockUploadService, ext string) {},
			wantErr:       true,
			errCode:       apperrors.ErrInvalidRequestFormat,
			description:   "Invalid cover image file type should fail",
		},
		{
			name:          "invalid file type fails",
			assetType:     string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension: ".pdf",
			setupRepo:     func(r *accountServiceMockAccountRepository) {},
			setupUpload:   func(u *accountServiceMockUploadService, ext string) {},
			wantErr:       true,
			errCode:       apperrors.ErrInvalidRequestFormat,
			description:   "Invalid file type should fail",
		},
		{
			name:                "user not authenticated fails",
			assetType:           string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension:       ".jpg",
			setupRepo:           func(r *accountServiceMockAccountRepository) {},
			setupUpload:         func(u *accountServiceMockUploadService, ext string) {},
			userUnauthenticated: true,
			wantErr:             true,
			description:         "Unauthenticated user should fail",
		},
		{
			name:          "upload error fails",
			assetType:     string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension: ".jpg",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = nil
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadError = errors.New("upload failed")
			},
			wantErr:     true,
			description: "Upload error should cause failure",
		},
		{
			name:          "create asset error fails",
			assetType:     string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension: ".jpg",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = nil
				r.createAssetError = errors.New("create failed")
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadedURL = "https://example.com/uploaded" + ext
			},
			wantErr:     true,
			description: "Create asset error should cause failure",
		},
		{
			name:          "delete old asset error fails",
			assetType:     string(valueobjects.AccountAssetTypeProfileImage),
			fileExtension: ".jpg",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				asset := &entities.AccountAsset{
					Id:   uuid.New(),
					Url:  "https://example.com/old.jpg",
					Type: valueobjects.AccountAssetTypeProfileImage,
				}
				r.accountAsset = asset
				r.deleteAssetByIDError = errors.New("delete failed")
			},
			setupUpload: func(u *accountServiceMockUploadService, ext string) {
				u.uploadedURL = "https://example.com/uploaded" + ext
			},
			wantErr:     true,
			description: "Delete old asset error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{}
			uploadSvc := &accountServiceMockUploadService{}

			tt.setupRepo(accountRepo)
			tt.setupUpload(uploadSvc, tt.fileExtension)

			currentUserService := &accountServiceMockCurrentUserService{
				currentUser: currentUser,
			}

			svc := newAccountServiceTestAuthService(accountRepo, nil, currentUserService, nil, nil, uploadSvc, nil)

			var err error
			if tt.userUnauthenticated {
				currentUserService.getError = errors.New("not authenticated")
			}

			fileHeader := &multipart.FileHeader{
				Filename: "test" + tt.fileExtension,
			}

			result, err := svc.UploadAsset(context.Background(), &commands.UploadAssetCommand{
				File: fileHeader,
				Type: tt.assetType,
			})

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCode != "" {
					var appErr *apperrors.AppError
					assert.True(t, errors.As(err, &appErr))
					assert.Equal(t, tt.errCode, appErr.Code)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				// The upload service returns the URL as configured in the mock
				assert.Equal(t, "https://example.com/uploaded"+tt.fileExtension, result.Url)

				if tt.expectOldDeleted {
					assert.True(t, accountRepo.deleteAssetCalled)
					assert.True(t, uploadSvc.deleteCalled)
				}

				assert.True(t, accountRepo.createAssetCalled)
			}
		})
	}
}

// DeleteAsset Tests

func TestAuthService_DeleteAsset(t *testing.T) {
	assetID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	asset := &entities.AccountAsset{
		Id:        assetID,
		AccountId: uuid.New(),
		Url:       "https://example.com/asset.jpg",
		Type:      valueobjects.AccountAssetTypeProfileImage,
	}

	tests := []struct {
		name        string
		setupRepo   func(*accountServiceMockAccountRepository)
		setupUpload func(*accountServiceMockUploadService)
		wantErr     bool
		description string
	}{
		{
			name: "delete asset succeeds",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = asset
			},
			setupUpload: func(u *accountServiceMockUploadService) {},
			wantErr:     false,
			description: "Deleting existing asset should succeed",
		},
		{
			name: "asset not found fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = nil
				r.getAssetByIDError = errors.New("not found")
			},
			setupUpload: func(u *accountServiceMockUploadService) {},
			wantErr:     true,
			description: "Non-existent asset should fail",
		},
		{
			name: "delete from repo error fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = asset
				r.deleteAssetByIDError = errors.New("delete failed")
			},
			setupUpload: func(u *accountServiceMockUploadService) {},
			wantErr:     true,
			description: "Delete from repo error should cause failure",
		},
		{
			name: "delete from storage error fails",
			setupRepo: func(r *accountServiceMockAccountRepository) {
				r.accountAsset = asset
			},
			setupUpload: func(u *accountServiceMockUploadService) {
				u.deleteError = errors.New("storage delete failed")
			},
			wantErr:     true,
			description: "Delete from storage error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{}
			uploadSvc := &accountServiceMockUploadService{}

			tt.setupRepo(accountRepo)
			tt.setupUpload(uploadSvc)

			svc := newAccountServiceTestAuthService(accountRepo, nil, nil, nil, nil, uploadSvc, nil)

			err := svc.DeleteAsset(context.Background(), &commands.DeleteAssetCommand{
				AssetId: assetID,
			})

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, accountRepo.deleteAssetCalled)
				assert.True(t, uploadSvc.deleteCalled)
				assert.Equal(t, asset.Url, uploadSvc.deletedURL)
			}
		})
	}
}

// DeleteAccount Tests

func TestAuthService_DeleteAccount(t *testing.T) {
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	currentUser := &shared.CurrentUser{
		Id:    userID,
		Type:  entities.ClientAccount,
		Email: "user@example.com",
	}

	tests := []struct {
		name             string
		setupCleanup     func(*accountServiceMockAccountCleanupService)
		setupCurrentUser func(*accountServiceMockCurrentUserService)
		wantErr          bool
		description      string
	}{
		{
			name: "delete account succeeds",
			setupCleanup: func(c *accountServiceMockAccountCleanupService) {
				c.cleanupError = nil
			},
			setupCurrentUser: func(u *accountServiceMockCurrentUserService) {
				u.currentUser = currentUser
			},
			wantErr:     false,
			description: "Deleting account should succeed",
		},
		{
			name:         "user not authenticated fails",
			setupCleanup: func(c *accountServiceMockAccountCleanupService) {},
			setupCurrentUser: func(u *accountServiceMockCurrentUserService) {
				u.getError = errors.New("not authenticated")
			},
			wantErr:     true,
			description: "Unauthenticated user should fail",
		},
		{
			name: "cleanup service error fails",
			setupCleanup: func(c *accountServiceMockAccountCleanupService) {
				c.cleanupError = errors.New("cleanup failed")
			},
			setupCurrentUser: func(u *accountServiceMockCurrentUserService) {
				u.currentUser = currentUser
			},
			wantErr:     true,
			description: "Cleanup service error should cause failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanupSvc := &accountServiceMockAccountCleanupService{}
			currentUserService := &accountServiceMockCurrentUserService{}

			tt.setupCleanup(cleanupSvc)
			tt.setupCurrentUser(currentUserService)

			svc := newAccountServiceTestAuthService(nil, nil, currentUserService, nil, nil, nil, cleanupSvc)

			err := svc.DeleteAccount(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, cleanupSvc.called)
				assert.Equal(t, userID, cleanupSvc.accountID)
				assert.Equal(t, currentUser.Type, cleanupSvc.accountType)
				assert.Equal(t, currentUser.Email, cleanupSvc.email)
			}
		})
	}
}

// RefreshToken Tests

func TestAuthService_RefreshToken_TrainerSubscriptionValidation(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")

	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	tests := []struct {
		name              string
		account           *entities.Account
		subscription      *entities.Subscription
		subscriptionError error
		wantErr           bool
		errCode           string
		description       string
	}{
		{
			name: "trainer with active subscription succeeds",
			account: func() *entities.Account {
				acc := newAccountServiceVerifiedTestAccount(t, "trainer@example.com", entities.TrainerAccount)
				acc.Id = userID
				return acc
			}(),
			subscription: func() *entities.Subscription {
				periodEnd := time.Now().UTC().Add(24 * time.Hour)
				return &entities.Subscription{
					UserID:           userID,
					CurrentPeriodEnd: &periodEnd,
					Status:           entities.SubscriptionStatusActive,
				}
			}(),
			wantErr:     false,
			description: "Trainer with active subscription should refresh token",
		},
		{
			name: "client without subscription succeeds",
			account: func() *entities.Account {
				acc := newAccountServiceVerifiedTestAccount(t, "client@example.com", entities.ClientAccount)
				acc.Id = userID
				return acc
			}(),
			subscription: nil,
			wantErr:      false,
			description:  "Client should refresh token without subscription check",
		},
		{
			name: "trainer with free access succeeds",
			account: func() *entities.Account {
				acc := newAccountServiceVerifiedTestAccount(t, "trainer@example.com", entities.TrainerAccount)
				acc.Id = userID
				acc.HasFreeAccess = true
				return acc
			}(),
			subscription: nil,
			wantErr:      false,
			description:  "Trainer with free access should refresh token",
		},
		{
			name: "trainer without subscription succeeds as free plan",
			account: func() *entities.Account {
				acc := newAccountServiceVerifiedTestAccount(t, "trainer@example.com", entities.TrainerAccount)
				acc.Id = userID
				return acc
			}(),
			subscription: nil,
			wantErr:      false,
			description:  "Trainer without subscription should refresh token as free plan",
		},
		{
			name: "trainer with expired subscription falls back to free plan",
			account: func() *entities.Account {
				acc := newAccountServiceVerifiedTestAccount(t, "trainer@example.com", entities.TrainerAccount)
				acc.Id = userID
				return acc
			}(),
			subscription: func() *entities.Subscription {
				periodEnd := time.Now().UTC().Add(-24 * time.Hour)
				return &entities.Subscription{
					UserID:           userID,
					CurrentPeriodEnd: &periodEnd,
					Status:           entities.SubscriptionStatusActive,
				}
			}(),
			wantErr:     false,
			description: "Trainer with expired subscription should refresh token as free plan",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountRepo := &accountServiceMockAccountRepository{
				accountByID: tt.account,
			}

			subRepo := &accountServiceMockSubscriptionRepository{
				latestActiveSubscription: tt.subscription,
				getLatestActiveError:     tt.subscriptionError,
			}

			svc := newAccountServiceTestAuthService(accountRepo, subRepo, nil, nil, nil, nil, nil)

			// Generate a valid refresh token for testing
			_, refreshToken, err := utils.GenerateAuthTokenPairs(tt.account.Id, string(tt.account.Email), tt.account.Type, tt.account.HasFreeAccess)
			require.NoError(t, err)

			authToken, err := svc.RefreshToken(context.Background(), &commands.RefreshTokenCommand{
				RefreshToken: refreshToken,
			})

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errCode != "" {
					var appErr *apperrors.AppError
					assert.True(t, errors.As(err, &appErr))
					assert.Equal(t, tt.errCode, appErr.Code)
				}
				assert.Empty(t, authToken)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, authToken)
			}
		})
	}
}

// Ensure all mocks implement their interfaces

var _ repositories.AccountRepository = (*accountServiceMockAccountRepository)(nil)
var _ repositories.SubscriptionRepository = (*accountServiceMockSubscriptionRepository)(nil)
var _ appinterfaces.CurrentUserService = (*accountServiceMockCurrentUserService)(nil)
var _ email.Sender = (*accountServiceMockEmailSender)(nil)
var _ cache.Client = (*accountServiceMockCacheClient)(nil)
var _ objectstorage.UploadService = (*accountServiceMockUploadService)(nil)
var _ appinterfaces.AccountCleanupService = (*accountServiceMockAccountCleanupService)(nil)

type recordingConfirmationSender struct {
	accounts []*entities.Account
	err      error
}

func (r *recordingConfirmationSender) SendFor(_ context.Context, account *entities.Account) error {
	r.accounts = append(r.accounts, account)
	return r.err
}

// #355: a reset link only goes to a confirmed address; an unconfirmed one gets
// the confirmation link instead (opening it proves the inbox).
func TestAuthService_ForgotPassword_UnconfirmedEmailGetsConfirmationInstead(t *testing.T) {
	account := newAccountServiceTestAccount(t, "user@example.com", fakePw("Strong"), entities.ClientAccount)
	cacheClient := newAccountServiceMockCacheClient()
	emailSender := &accountServiceMockEmailSender{}
	accountRepo := &accountServiceMockAccountRepository{accountByEmail: account}
	confirm := &recordingConfirmationSender{}
	svc := newAccountServiceTestAuthService(accountRepo, nil, nil, emailSender, cacheClient, nil, nil)
	svc.WithEmailConfirmation(confirm)

	require.NoError(t, svc.ForgotPassword(context.Background(), &commands.ForgotPasswordCommand{Email: "user@example.com"}))
	assert.False(t, emailSender.sent, "no reset link to an unconfirmed address")
	require.Len(t, confirm.accounts, 1)
	assert.Equal(t, account.Id, confirm.accounts[0].Id)

	confirm.err = errFake
	require.ErrorIs(t, svc.ForgotPassword(context.Background(), &commands.ForgotPasswordCommand{Email: "user@example.com"}), errFake)

	verified := newAccountServiceVerifiedTestAccount(t, "user@example.com", entities.ClientAccount)
	accountRepo.accountByEmail = verified
	confirm.err = nil
	require.NoError(t, svc.ForgotPassword(context.Background(), &commands.ForgotPasswordCommand{Email: "user@example.com"}))
	assert.True(t, emailSender.sent, "confirmed address gets the reset link")
	assert.Len(t, confirm.accounts, 2, "no confirmation email for a confirmed address (2 = the two unconfirmed attempts above)")
}
