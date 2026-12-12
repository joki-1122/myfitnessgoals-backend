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

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

// ---------------------------------------------------------------------------
// Stubs
// ---------------------------------------------------------------------------

type activationCampaignTrainerRepoStub struct {
	trainerIDs    []uuid.UUID
	listErr       error
	markedIDs     []uuid.UUID
	markedAt      time.Time
	markCallCount int
	markErr       error
}

func (r *activationCampaignTrainerRepoStub) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.trainerIDs, nil
}

func (r *activationCampaignTrainerRepoStub) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (r *activationCampaignTrainerRepoStub) MarkActivationCampaignNotified(_ context.Context, ids []uuid.UUID, at time.Time) error {
	r.markCallCount++
	r.markedIDs = append([]uuid.UUID(nil), ids...)
	r.markedAt = at
	return r.markErr
}

// Unused TrainerRepository methods — satisfy the interface.
func (r *activationCampaignTrainerRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}
func (r *activationCampaignTrainerRepoStub) Create(_ context.Context, _ *entities.Trainer) error {
	return nil
}
func (r *activationCampaignTrainerRepoStub) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}
func (r *activationCampaignTrainerRepoStub) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	return nil, nil
}
func (r *activationCampaignTrainerRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}
func (r *activationCampaignTrainerRepoStub) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (r *activationCampaignTrainerRepoStub) Update(_ context.Context, _ *entities.Trainer) error {
	return nil
}
func (r *activationCampaignTrainerRepoStub) CountTotal(_ context.Context) (int64, error) {
	return 0, nil
}
func (r *activationCampaignTrainerRepoStub) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type activationCampaignNotificationStub struct {
	accountIDs  []uuid.UUID
	titleKey    string
	bodyKey     string
	action      string
	syncTargets []string
	pushErr     error
	pushCalls   int
}

func (n *activationCampaignNotificationStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}
func (n *activationCampaignNotificationStub) PushAction(_ context.Context, ids uuid.UUIDs, title, body, action string, targets ...string) error {
	n.pushCalls++
	n.accountIDs = append([]uuid.UUID(nil), ids...)
	n.titleKey = title
	n.bodyKey = body
	n.action = action
	n.syncTargets = append([]string(nil), targets...)
	return n.pushErr
}
func (n *activationCampaignNotificationStub) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}
func (n *activationCampaignNotificationStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (n *activationCampaignNotificationStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}
func (n *activationCampaignNotificationStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (n *activationCampaignNotificationStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestPortfolioActivationCampaignService_Run_NoEligibleTrainers(t *testing.T) {
	repo := &activationCampaignTrainerRepoStub{}
	notif := &activationCampaignNotificationStub{}

	svc := NewPortfolioActivationCampaignService(repo, notif, &testLogger{})
	result, err := svc.Run(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 0, result.ScannedTrainers)
	assert.Equal(t, 0, result.EligibleTrainers)
	assert.Equal(t, 0, result.NotifiedTrainers)
	assert.Equal(t, 0, notif.pushCalls)
}

func TestPortfolioActivationCampaignService_Run_EligibleTrainersReceivePush(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	trainerIDs := []uuid.UUID{uuid.New(), uuid.New()}
	repo := &activationCampaignTrainerRepoStub{trainerIDs: trainerIDs}
	notif := &activationCampaignNotificationStub{}

	svc := NewPortfolioActivationCampaignService(repo, notif, &testLogger{})
	result, err := svc.Run(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.ScannedTrainers)
	assert.Equal(t, 2, result.EligibleTrainers)
	assert.Equal(t, 2, result.NotifiedTrainers)
	assert.Equal(t, 1, notif.pushCalls)
	assert.Equal(t, trainerIDs, notif.accountIDs)
	assert.Equal(t, localization.KeyPortfolioActivationTitle, notif.titleKey)
	assert.Equal(t, localization.KeyPortfolioActivationBody, notif.bodyKey)
	assert.Equal(t, ActionPortfolioActivation, notif.action,
		"campaign push must carry the portfolio_activation action so mobile can deep-link")
	assert.Equal(t, []string{SyncTrainers}, notif.syncTargets)
}

func TestPortfolioActivationCampaignService_Run_RepositoryError(t *testing.T) {
	repo := &activationCampaignTrainerRepoStub{listErr: errors.New("db failed")}
	notif := &activationCampaignNotificationStub{}

	svc := NewPortfolioActivationCampaignService(repo, notif, &testLogger{})
	result, err := svc.Run(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 0, notif.pushCalls)
}

func TestPortfolioActivationCampaignService_Run_PushFailureDoesNotFailCronRun(t *testing.T) {
	repo := &activationCampaignTrainerRepoStub{trainerIDs: []uuid.UUID{uuid.New()}}
	notif := &activationCampaignNotificationStub{pushErr: errors.New("fcm failed")}

	svc := NewPortfolioActivationCampaignService(repo, notif, &testLogger{})
	result, err := svc.Run(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.EligibleTrainers)
	assert.Equal(t, 0, result.NotifiedTrainers)
	assert.Equal(t, 1, notif.pushCalls)
	assert.Equal(t, 0, repo.markCallCount, "must not mark trainers notified when push failed")
}

func TestPortfolioActivationCampaignService_Run_MarksTrainersAfterSuccessfulPush(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	trainerIDs := []uuid.UUID{uuid.New(), uuid.New()}
	repo := &activationCampaignTrainerRepoStub{trainerIDs: trainerIDs}
	notif := &activationCampaignNotificationStub{}

	svc := NewPortfolioActivationCampaignService(repo, notif, &testLogger{})
	before := time.Now().UTC()
	result, err := svc.Run(context.Background())
	after := time.Now().UTC()

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.NotifiedTrainers)
	assert.Equal(t, 1, repo.markCallCount, "must mark trainers notified exactly once per cron run")
	assert.Equal(t, trainerIDs, repo.markedIDs)
	assert.True(t, !repo.markedAt.Before(before) && !repo.markedAt.After(after),
		"notifiedAt must be the wall-clock time of the push")
}

func TestPortfolioActivationCampaignService_Run_MarkFailureDoesNotFailCronRun(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	trainerIDs := []uuid.UUID{uuid.New()}
	repo := &activationCampaignTrainerRepoStub{
		trainerIDs: trainerIDs,
		markErr:    errors.New("db unavailable"),
	}
	notif := &activationCampaignNotificationStub{}

	svc := NewPortfolioActivationCampaignService(repo, notif, &testLogger{})
	result, err := svc.Run(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.NotifiedTrainers, "push succeeded so the run is not failed by a downstream mark error")
	assert.Equal(t, 1, repo.markCallCount)
}

func (n *activationCampaignNotificationStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
