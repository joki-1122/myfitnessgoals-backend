package services

import (
	"context"
	"errors"
	"testing"
	"time"

	shared "myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type affiliateCurrentUserStub struct {
	user    *shared.CurrentUser
	trainer *entities.Trainer
}

func (s *affiliateCurrentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	return s.user, nil
}

func (s *affiliateCurrentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return s.trainer, nil
}

func (s *affiliateCurrentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type affiliateRepoStub struct {
	affiliate     *entities.TrainerAffiliate
	adminItems    []repositories.AdminAffiliateInviteItem
	adminTotal    int64
	createCalled  bool
	existsByCode  []string
	existsResults []bool
	existsErr     error
	updateCalled  bool
	deleteCalled  bool
	deleteID      uuid.UUID
	deleteErr     error
	getByIDErr    error
}

func (s *affiliateRepoStub) Create(_ context.Context, affiliate *entities.TrainerAffiliate) error {
	s.createCalled = true
	s.affiliate = affiliate
	return nil
}

func (s *affiliateRepoStub) GetByTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerAffiliate, error) {
	return s.affiliate, nil
}

func (s *affiliateRepoStub) GetByID(_ context.Context, _ uuid.UUID) (*entities.TrainerAffiliate, error) {
	if s.getByIDErr != nil {
		return nil, s.getByIDErr
	}
	return s.affiliate, nil
}

func (s *affiliateRepoStub) Delete(_ context.Context, id uuid.UUID) error {
	s.deleteCalled = true
	s.deleteID = id
	if s.deleteErr != nil {
		return s.deleteErr
	}
	s.affiliate = nil
	return nil
}

func (s *affiliateRepoStub) GetByReferralCode(_ context.Context, _ string) (*entities.TrainerAffiliate, error) {
	return s.affiliate, nil
}

func (s *affiliateRepoStub) ExistsByReferralCode(_ context.Context, code string) (bool, error) {
	if s.existsErr != nil {
		return false, s.existsErr
	}
	idx := len(s.existsByCode)
	s.existsByCode = append(s.existsByCode, code)
	if len(s.existsResults) > idx {
		return s.existsResults[idx], nil
	}
	return false, nil
}

func (s *affiliateRepoStub) Update(_ context.Context, affiliate *entities.TrainerAffiliate) error {
	s.updateCalled = true
	s.affiliate = affiliate
	return nil
}

func (s *affiliateRepoStub) GetAdminPaginated(_ context.Context, _, _ int, _, _ string) ([]repositories.AdminAffiliateInviteItem, int64, error) {
	return s.adminItems, s.adminTotal, nil
}

type affiliateTrainerRepoStub struct {
	trainer *entities.Trainer
	err     error
}

func (s *affiliateTrainerRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (s *affiliateTrainerRepoStub) Create(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (s *affiliateTrainerRepoStub) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (s *affiliateTrainerRepoStub) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.trainer, nil
}

func (s *affiliateTrainerRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}

func (s *affiliateTrainerRepoStub) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (s *affiliateTrainerRepoStub) Update(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (s *affiliateTrainerRepoStub) CountTotal(_ context.Context) (int64, error) {
	return 0, nil
}

func (s *affiliateTrainerRepoStub) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (s *affiliateTrainerRepoStub) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (s *affiliateTrainerRepoStub) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (s *affiliateTrainerRepoStub) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type referralRepoStub struct {
	activeTrial  *entities.TrainerReferral
	summary      repositories.ReferralSummary
	items        []repositories.ReferralHistoryItem
	total        int64
	expireCalled bool
	expireErr    error
	convertedID  uuid.UUID
}

func (s *referralRepoStub) Create(_ context.Context, _ *entities.TrainerReferral) error {
	return nil
}

func (s *referralRepoStub) GetActiveTrialByTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (*entities.TrainerReferral, error) {
	return s.activeTrial, nil
}

func (s *referralRepoStub) GetActiveTrialsByReferredTrainerIDs(_ context.Context, _ []uuid.UUID, _ time.Time) (map[uuid.UUID]*entities.TrainerReferral, error) {
	return nil, nil
}

func (s *referralRepoStub) GetLatestUnconvertedByReferredTrainerID(_ context.Context, _ uuid.UUID) (*entities.TrainerReferral, error) {
	return nil, nil
}

func (s *referralRepoStub) MarkConverted(_ context.Context, referralID uuid.UUID, _ string, _ time.Time) error {
	s.convertedID = referralID
	return nil
}

func (s *referralRepoStub) MarkExpired(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (s *referralRepoStub) ExpireOverdueByAffiliateTrainerID(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	s.expireCalled = true
	if s.expireErr != nil {
		return 0, s.expireErr
	}
	return 1, nil
}

func (s *referralRepoStub) GetByAffiliateTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int) ([]repositories.ReferralHistoryItem, int64, error) {
	return s.items, s.total, nil
}

func (s *referralRepoStub) GetSummaryByAffiliateTrainerID(_ context.Context, _ uuid.UUID) (repositories.ReferralSummary, error) {
	return s.summary, nil
}

func TestAffiliateService_Enroll_CreatesAffiliate(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	affiliateRepo := &affiliateRepoStub{}
	referralRepo := &referralRepoStub{}

	svc := NewAffiliateService(currentUser, affiliateRepo, referralRepo, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.Enroll(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, affiliateRepo.createCalled)
	assert.True(t, result.IsEnrolled)
	assert.NotEmpty(t, result.ReferralCode)
	assert.Equal(t, string(entities.TrainerAffiliateStatusActive), result.Status)
}

func TestAffiliateService_GetReferrals_ReturnsPaginatedHistory(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	referral := entities.NewTrainerReferral(uuid.New(), uuid.New(), "AFF12345", time.Now().UTC())
	referralRepo := &referralRepoStub{
		items: []repositories.ReferralHistoryItem{
			{
				Referral:             *referral,
				ReferredTrainerName:  "Jane Smith",
				ReferredTrainerEmail: "jane@example.com",
			},
		},
		total: 1,
	}

	svc := NewAffiliateService(currentUser, &affiliateRepoStub{}, referralRepo, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.GetReferrals(context.Background(), 1, 10)

	require.NoError(t, err)
	assert.True(t, referralRepo.expireCalled)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "Jane Smith", result.Items[0].ReferredName)
}

func TestAffiliateService_GetMe_ExpireOverdueFails_ReturnsError(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	referralRepo := &referralRepoStub{expireErr: errors.New("db unavailable")}

	svc := NewAffiliateService(currentUser, &affiliateRepoStub{}, referralRepo, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.GetMe(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, referralRepo.expireCalled)
}

func TestAffiliateService_GetMe_NoAffiliate_ReturnsEmptySummary(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	referralRepo := &referralRepoStub{}

	svc := NewAffiliateService(currentUser, &affiliateRepoStub{}, referralRepo, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.GetMe(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.IsEnrolled)
	assert.True(t, referralRepo.expireCalled)
}

func TestAffiliateService_GetMe_ReturnsAffiliateSummary(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	affiliate := entities.NewTrainerAffiliate(trainerID, uuid.New(), "AFF12345")
	affiliateRepo := &affiliateRepoStub{affiliate: affiliate}
	referralRepo := &referralRepoStub{
		summary: repositories.ReferralSummary{
			TrialCount:     2,
			ConvertedCount: 1,
			ExpiredCount:   1,
		},
	}

	svc := NewAffiliateService(currentUser, affiliateRepo, referralRepo, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.GetMe(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.IsEnrolled)
	assert.Equal(t, affiliate.ReferralCode, result.ReferralCode)
	assert.Equal(t, string(entities.TrainerAffiliateStatusActive), result.Status)
	assert.EqualValues(t, 2, result.TrialCount)
	assert.EqualValues(t, 1, result.ConvertedCount)
	assert.EqualValues(t, 1, result.ExpiredCount)
	assert.True(t, referralRepo.expireCalled)
}

func TestAffiliateService_Enroll_RetriesOnReferralCodeCollision(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	affiliateRepo := &affiliateRepoStub{
		existsResults: []bool{true, false},
	}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.Enroll(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, affiliateRepo.createCalled)
	assert.NotEmpty(t, result.ReferralCode)
}

func TestAffiliateService_InviteTrainer_CreatesPendingAffiliateContract(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: uuid.New(), Type: entities.AdminAccount, Email: "admin@example.com"},
	}
	trainerRepo := &affiliateTrainerRepoStub{
		trainer: &entities.Trainer{
			Id:        trainerID,
			FirstName: "Ana",
			LastName:  "Horvat",
			Account: &entities.Account{
				Id:    accountID,
				Email: valueobjects.Email("ana@example.com"),
			},
		},
	}
	affiliateRepo := &affiliateRepoStub{}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, trainerRepo, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.InviteTrainer(context.Background(), trainerID, "Affiliate contract", 12.5)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, affiliateRepo.createCalled)
	require.NotNil(t, affiliateRepo.affiliate)
	assert.False(t, affiliateRepo.affiliate.IsActive)
	assert.Equal(t, entities.TrainerAffiliateStatusPending, affiliateRepo.affiliate.Status)
	assert.Equal(t, 12.5, affiliateRepo.affiliate.CommissionPercentage)
	assert.Equal(t, "Affiliate contract", affiliateRepo.affiliate.ContractTerms)
	assert.Equal(t, "admin@example.com", affiliateRepo.affiliate.InvitedByAdminEmail)
	assert.Equal(t, "pending", result.Status)
	assert.Equal(t, 12.5, result.CommissionPercentage)
	assert.Empty(t, result.ReferralCode)
}

func TestAffiliateService_AcceptInvitation_ActivatesAffiliateAndReturnsCode(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount, Email: "trainer@example.com"},
		trainer: &entities.Trainer{Id: trainerID},
	}
	affiliate := entities.NewPendingTrainerAffiliate(trainerID, trainerID, "AFF12345", 15, "Affiliate contract", "admin@example.com")
	affiliateRepo := &affiliateRepoStub{affiliate: affiliate}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.AcceptInvitation(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, affiliateRepo.updateCalled)
	assert.True(t, affiliateRepo.affiliate.IsActive)
	assert.Equal(t, entities.TrainerAffiliateStatusActive, affiliateRepo.affiliate.Status)
	assert.NotNil(t, affiliateRepo.affiliate.ContractAcceptedAt)
	assert.Equal(t, "AFF12345", result.ReferralCode)
	assert.Equal(t, "active", result.Status)
}

func TestAffiliateService_RejectInvitation_MarksAffiliateRejected(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount, Email: "trainer@example.com"},
		trainer: &entities.Trainer{Id: trainerID},
	}
	affiliate := entities.NewPendingTrainerAffiliate(trainerID, trainerID, "AFF12345", 10, "Affiliate contract", "admin@example.com")
	affiliateRepo := &affiliateRepoStub{affiliate: affiliate}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.RejectInvitation(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, affiliateRepo.updateCalled)
	assert.False(t, affiliateRepo.affiliate.IsActive)
	assert.Equal(t, entities.TrainerAffiliateStatusRejected, affiliateRepo.affiliate.Status)
	assert.NotNil(t, affiliateRepo.affiliate.RejectedAt)
	assert.Equal(t, "rejected", result.Status)
}

func TestAffiliateService_InviteTrainer_InvalidCommission_ReturnsValidationError(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: uuid.New(), Type: entities.AdminAccount, Email: "admin@example.com"},
	}
	trainerRepo := &affiliateTrainerRepoStub{
		trainer: &entities.Trainer{
			Id:        trainerID,
			FirstName: "Ana",
			LastName:  "Horvat",
			Account: &entities.Account{
				Id:    accountID,
				Email: valueobjects.Email("ana@example.com"),
			},
		},
	}
	affiliateRepo := &affiliateRepoStub{}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, trainerRepo, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.InviteTrainer(context.Background(), trainerID, "Affiliate contract", 20.01)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.False(t, affiliateRepo.createCalled)
}

func TestAffiliateService_GetReferrals_ExpireOverdueFails_ReturnsError(t *testing.T) {
	trainerID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{
			Id: trainerID,
		},
	}
	referralRepo := &referralRepoStub{expireErr: errors.New("db unavailable")}

	svc := NewAffiliateService(currentUser, &affiliateRepoStub{}, referralRepo, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.GetReferrals(context.Background(), 1, 10)

	require.Error(t, err)
	assert.True(t, referralRepo.expireCalled)
	assert.Empty(t, result.Items)
}

// Bug 2: ContractAcceptedAt must be populated when an affiliate self-enrolls
// (status=active directly, no separate accept step), so the admin invites
// table shows the acceptance timestamp instead of "-".
func TestAffiliateService_Enroll_SetsContractAcceptedAt(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user:    &shared.CurrentUser{Id: accountID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{Id: trainerID},
	}
	affiliateRepo := &affiliateRepoStub{}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.Enroll(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, affiliateRepo.affiliate)
	require.NotNil(t, affiliateRepo.affiliate.ContractAcceptedAt, "ContractAcceptedAt must be populated when self-enrolling as active")
	assert.False(t, affiliateRepo.affiliate.ContractAcceptedAt.IsZero())
	assert.NotNil(t, result.ContractAcceptedAt)
}

// Bug 2: When an admin invitation has been rejected/inactive and the trainer
// re-enrolls (becomes active again), ContractAcceptedAt must be populated.
func TestAffiliateService_Enroll_ReActivate_SetsContractAcceptedAtIfNil(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user:    &shared.CurrentUser{Id: accountID, Type: entities.TrainerAccount},
		trainer: &entities.Trainer{Id: trainerID},
	}
	// Existing affiliate is currently inactive (e.g. just-created pending row
	// without contract terms) and has no ContractAcceptedAt yet.
	existing := &entities.TrainerAffiliate{
		ID:                 uuid.New(),
		TrainerID:          trainerID,
		AccountID:          accountID,
		ReferralCode:       "AFF12345",
		IsActive:           false,
		Status:             entities.TrainerAffiliateStatusPending,
		EnrolledAt:         time.Now().UTC().Add(-time.Hour),
		ContractAcceptedAt: nil,
	}
	affiliateRepo := &affiliateRepoStub{affiliate: existing}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.Enroll(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, affiliateRepo.updateCalled)
	require.NotNil(t, affiliateRepo.affiliate.ContractAcceptedAt, "re-activation must populate ContractAcceptedAt if it was nil")
	assert.True(t, affiliateRepo.affiliate.IsActive)
	assert.Equal(t, entities.TrainerAffiliateStatusActive, affiliateRepo.affiliate.Status)
}

// Bug 4/5: Re-inviting an already-active affiliate must return 409 and leave
// the original affiliate untouched, so it does not vanish from the admin list.
func TestAffiliateService_InviteTrainer_AlreadyActive_ReturnsConflict(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: uuid.New(), Type: entities.AdminAccount, Email: "admin@example.com"},
	}
	trainerRepo := &affiliateTrainerRepoStub{
		trainer: &entities.Trainer{
			Id:        trainerID,
			FirstName: "Ana",
			LastName:  "Horvat",
			Account: &entities.Account{
				Id:    accountID,
				Email: valueobjects.Email("ana@example.com"),
			},
		},
	}
	now := time.Now().UTC().Add(-24 * time.Hour)
	existing := &entities.TrainerAffiliate{
		ID:                   uuid.New(),
		TrainerID:            trainerID,
		AccountID:            accountID,
		ReferralCode:         "AFF99999",
		IsActive:             true,
		Status:               entities.TrainerAffiliateStatusActive,
		CommissionPercentage: 10,
		ContractTerms:        "old terms",
		ContractAcceptedAt:   &now,
		EnrolledAt:           now,
	}
	affiliateRepo := &affiliateRepoStub{affiliate: existing}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, trainerRepo, &mockTrainerNotificationService{}, &testLogger{})

	result, err := svc.InviteTrainer(context.Background(), trainerID, "new contract terms", 15)

	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 409, appErr.HTTPStatus)
	// Original active affiliate must be left untouched (no update, no recreate).
	assert.False(t, affiliateRepo.updateCalled)
	assert.False(t, affiliateRepo.createCalled)
	assert.Equal(t, entities.TrainerAffiliateStatusActive, affiliateRepo.affiliate.Status)
	assert.True(t, affiliateRepo.affiliate.IsActive)
	assert.Equal(t, "old terms", affiliateRepo.affiliate.ContractTerms)
	assert.Equal(t, 10.0, affiliateRepo.affiliate.CommissionPercentage)
}

// Bug 4: CancelInvitation hard-deletes a pending affiliate row and triggers a sync.
func TestAffiliateService_CancelInvitation_HappyPath(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: uuid.New(), Type: entities.AdminAccount, Email: "admin@example.com"},
	}
	affiliate := entities.NewPendingTrainerAffiliate(trainerID, accountID, "AFF12345", 12.5, "Affiliate contract", "admin@example.com")
	affiliateRepo := &affiliateRepoStub{affiliate: affiliate}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	err := svc.CancelInvitation(context.Background(), affiliate.ID)

	require.NoError(t, err)
	assert.True(t, affiliateRepo.deleteCalled)
	assert.Equal(t, affiliate.ID, affiliateRepo.deleteID)
}

// Bug 4: CancelInvitation must return 409 if the affiliate is not pending
// (active or rejected); we do not delete already-active enrollments.
func TestAffiliateService_CancelInvitation_NotPending_ReturnsConflict(t *testing.T) {
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: uuid.New(), Type: entities.AdminAccount, Email: "admin@example.com"},
	}
	now := time.Now().UTC()
	active := &entities.TrainerAffiliate{
		ID:                 uuid.New(),
		TrainerID:          uuid.New(),
		AccountID:          uuid.New(),
		ReferralCode:       "AFF77777",
		IsActive:           true,
		Status:             entities.TrainerAffiliateStatusActive,
		ContractAcceptedAt: &now,
		EnrolledAt:         now,
	}
	affiliateRepo := &affiliateRepoStub{affiliate: active}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	err := svc.CancelInvitation(context.Background(), active.ID)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 409, appErr.HTTPStatus)
	assert.False(t, affiliateRepo.deleteCalled)
}

// Bug 4: CancelInvitation returns 404 when the affiliate row does not exist.
func TestAffiliateService_CancelInvitation_NotFound(t *testing.T) {
	currentUser := &affiliateCurrentUserStub{
		user: &shared.CurrentUser{Id: uuid.New(), Type: entities.AdminAccount, Email: "admin@example.com"},
	}
	affiliateRepo := &affiliateRepoStub{affiliate: nil}

	svc := NewAffiliateService(currentUser, affiliateRepo, &referralRepoStub{}, &affiliateTrainerRepoStub{}, &mockTrainerNotificationService{}, &testLogger{})

	err := svc.CancelInvitation(context.Background(), uuid.New())

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 404, appErr.HTTPStatus)
	assert.False(t, affiliateRepo.deleteCalled)
}
