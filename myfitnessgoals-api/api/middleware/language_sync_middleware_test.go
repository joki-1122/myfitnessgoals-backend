package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type languageSyncAccountRepoStub struct {
	account *entities.Account
	updated chan *entities.Account
	// lastActive, when non-nil, receives the id passed to UpdateLastActiveAt so tests
	// can observe the fire-and-forget activity write.
	lastActive chan uuid.UUID
}

func (s *languageSyncAccountRepoStub) Create(context.Context, *entities.Account) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) GetAccountByEmail(context.Context, string) (*entities.Account, error) {
	return nil, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) Update(_ context.Context, account *entities.Account) error {
	s.account = account
	select {
	case s.updated <- account:
	default:
	}
	return nil
}

func (s *languageSyncAccountRepoStub) UpdateLastActiveAt(_ context.Context, id uuid.UUID, _ time.Time) error {
	select {
	case s.lastActive <- id:
	default:
	}
	return nil
}

func (s *languageSyncAccountRepoStub) GetAccountById(_ context.Context, id uuid.UUID) (*entities.Account, error) {
	if s.account == nil || s.account.Id != id {
		return nil, errors.New("account not found")
	}
	return s.account, nil
}

func (s *languageSyncAccountRepoStub) GetFcmTokensByIds(context.Context, []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) CreateAccountAsset(context.Context, *entities.AccountAsset) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) GetAccountAssetById(context.Context, uuid.UUID) (*entities.AccountAsset, error) {
	return nil, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) DeleteAccountAssetById(context.Context, uuid.UUID) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) GetAccountAssetByType(context.Context, uuid.UUID, string) (*entities.AccountAsset, error) {
	return nil, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) GetAccountForUpdate(context.Context, uuid.UUID) (*entities.Account, error) {
	return nil, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) Transaction(context.Context, func(context.Context, repositories.AccountRepository) error) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) TransactionWithClient(context.Context, func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) TransactionWithTrainer(context.Context, func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) TransactionWithTrainerAndReferral(context.Context, func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) AnonymizeAccount(context.Context, uuid.UUID, string) error {
	return errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) CountTrainersWithFreeAccess(context.Context) (int64, error) {
	return 0, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) CountTrainersPendingVerification(context.Context) (int64, error) {
	return 0, errors.New("not implemented")
}

func (s *languageSyncAccountRepoStub) CountTrainersVerifiedSince(context.Context, time.Time) (int64, error) {
	return 0, errors.New("not implemented")
}

type languageSyncCurrentUserStub struct {
	user *shared.CurrentUser
}

func (s *languageSyncCurrentUserStub) Get(ctx context.Context) (*shared.CurrentUser, error) {
	authToken, ok := contextutils.GetAuthToken(ctx)
	if !ok || authToken == "" {
		return nil, errors.New("missing auth token")
	}
	return s.user, nil
}

func (s *languageSyncCurrentUserStub) GetCurrentTrainer(context.Context) (*entities.Trainer, error) {
	return nil, errors.New("not implemented")
}

func (s *languageSyncCurrentUserStub) GetCurrentClient(context.Context) (*entities.Client, error) {
	return nil, errors.New("not implemented")
}

func TestLanguageSyncMiddleware_UpdatesDeviceLanguageFromDetachedContext(t *testing.T) {
	langCache = sync.Map{}

	userID := uuid.New()
	repo := &languageSyncAccountRepoStub{
		account: &entities.Account{Id: userID, DeviceLanguage: "en"},
		updated: make(chan *entities.Account, 1),
	}
	currentUser := &languageSyncCurrentUserStub{
		user: &shared.CurrentUser{Id: userID},
	}

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("Accept-Language", "hr")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler := LanguageSyncMiddleware(repo, currentUser)(func(c echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	err := handler(c)
	require.NoError(t, err)

	select {
	case updated := <-repo.updated:
		assert.Equal(t, "hr", updated.DeviceLanguage)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for language sync update")
	}
}

func TestNormalizeLanguage_HandlesUppercaseAndWeightedHeaders(t *testing.T) {
	assert.Equal(t, "hr", normalizeLanguage("HR"))
	assert.Equal(t, "hr", normalizeLanguage("HR-HR"))
	assert.Equal(t, "hr", normalizeLanguage(" HR-HR,EN;q=0.8 "))
	assert.Equal(t, "en", normalizeLanguage("EN-US,en;q=0.9"))
}
