package services

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

type subscriptionReminderRepoStub struct {
	subscriptions     []*entities.Subscription
	listErr           error
	markErrFor        map[uuid.UUID]error
	listCalls         int
	lastDaysBefore    int
	markedReminderIDs []uuid.UUID
}

func (r *subscriptionReminderRepoStub) Create(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (r *subscriptionReminderRepoStub) Upsert(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (r *subscriptionReminderRepoStub) GetByID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) GetByStripeSubscriptionID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) GetByUserID(_ context.Context, _ string) (*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) GetLatestActiveByUserID(_ context.Context, _ uuid.UUID) (*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) Update(_ context.Context, _ *entities.Subscription) error {
	return nil
}

func (r *subscriptionReminderRepoStub) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *subscriptionReminderRepoStub) ListByStatus(_ context.Context, _ entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) ListActiveSubscriptions(_ context.Context) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) GetActiveByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) GetLatestByUserIDs(_ context.Context, _ []uuid.UUID) ([]*entities.Subscription, error) {
	return nil, nil
}

func (r *subscriptionReminderRepoStub) GetSubscriptionStats(_ context.Context) (repositories.SubscriptionStats, error) {
	return repositories.SubscriptionStats{}, nil
}

func (r *subscriptionReminderRepoStub) ListSubscriptionsForReminder(_ context.Context, daysBefore int) ([]*entities.Subscription, error) {
	r.listCalls++
	r.lastDaysBefore = daysBefore
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.subscriptions, nil
}

func (r *subscriptionReminderRepoStub) MarkReminderSent(_ context.Context, id uuid.UUID) error {
	if err, ok := r.markErrFor[id]; ok {
		return err
	}
	r.markedReminderIDs = append(r.markedReminderIDs, id)
	return nil
}

type subscriptionReminderNotificationStub struct {
	pushSyncErr    error
	pushSyncErrFor map[uuid.UUID]error
	calls          []pushSyncRecord
}

type pushSyncRecord struct {
	accountIDs  []uuid.UUID
	titleKey    string
	bodyKey     string
	syncTargets []string
}

func (n *subscriptionReminderNotificationStub) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}

func (n *subscriptionReminderNotificationStub) PushSync(_ context.Context, accountIDs uuid.UUIDs, titleKey, bodyKey string, syncTargets ...string) error {
	n.calls = append(n.calls, pushSyncRecord{
		accountIDs:  append([]uuid.UUID(nil), accountIDs...),
		titleKey:    titleKey,
		bodyKey:     bodyKey,
		syncTargets: append([]string(nil), syncTargets...),
	})
	if len(accountIDs) == 1 {
		if err, ok := n.pushSyncErrFor[accountIDs[0]]; ok {
			return err
		}
	}
	return n.pushSyncErr
}

func (n *subscriptionReminderNotificationStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *subscriptionReminderNotificationStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *subscriptionReminderNotificationStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *subscriptionReminderNotificationStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

func newReminderSubscription(userID uuid.UUID) *entities.Subscription {
	return &entities.Subscription{
		ID:                   uuid.New(),
		UserID:               userID,
		StripeSubscriptionID: "sub_" + uuid.NewString(),
		StripeCustomerID:     "cus_" + uuid.NewString(),
		StripePriceID:        "price_pro",
		Plan:                 "pro",
		Status:               entities.SubscriptionStatusActive,
		CancelAtPeriodEnd:    false,
	}
}

func TestSubscriptionReminderService_SendReminders_NoMatches(t *testing.T) {
	repo := &subscriptionReminderRepoStub{}
	notif := &subscriptionReminderNotificationStub{}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 0, result.Scanned)
	assert.Equal(t, 0, result.Notified)
	assert.Equal(t, 0, result.Failed)
	assert.Empty(t, notif.calls)
	assert.Equal(t, 1, repo.listCalls)
	assert.Equal(t, SubscriptionReminderDaysBefore, repo.lastDaysBefore)
	assert.Empty(t, repo.markedReminderIDs)
}

func TestSubscriptionReminderService_SendReminders_NotifiesAndMarks(t *testing.T) {
	user := uuid.New()
	sub := newReminderSubscription(user)

	repo := &subscriptionReminderRepoStub{subscriptions: []*entities.Subscription{sub}}
	notif := &subscriptionReminderNotificationStub{}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.Scanned)
	assert.Equal(t, 1, result.Notified)
	assert.Equal(t, 0, result.Failed)

	require.Len(t, notif.calls, 1)
	call := notif.calls[0]
	assert.Equal(t, []uuid.UUID{user}, call.accountIDs)
	assert.Equal(t, localization.KeySubscriptionExpiringTitle, call.titleKey)
	assert.Equal(t, localization.KeySubscriptionExpiringBody, call.bodyKey)
	assert.Equal(t, []string{SyncTrainers}, call.syncTargets)

	assert.Equal(t, []uuid.UUID{sub.ID}, repo.markedReminderIDs)
}

func TestSubscriptionReminderService_SendReminders_RepoErrorPropagates(t *testing.T) {
	repo := &subscriptionReminderRepoStub{listErr: errors.New("db down")}
	notif := &subscriptionReminderNotificationStub{}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Empty(t, notif.calls)
	assert.Empty(t, repo.markedReminderIDs)
}

func TestSubscriptionReminderService_SendReminders_PushErrorDoesNotMark(t *testing.T) {
	user := uuid.New()
	sub := newReminderSubscription(user)

	repo := &subscriptionReminderRepoStub{subscriptions: []*entities.Subscription{sub}}
	notif := &subscriptionReminderNotificationStub{pushSyncErr: errors.New("fcm failed")}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.Scanned)
	assert.Equal(t, 0, result.Notified)
	assert.Equal(t, 1, result.Failed)
	assert.Empty(t, repo.markedReminderIDs)
}

func TestSubscriptionReminderService_SendReminders_PartialFailureContinues(t *testing.T) {
	failingUser := uuid.New()
	okUser := uuid.New()
	failingSub := newReminderSubscription(failingUser)
	okSub := newReminderSubscription(okUser)

	repo := &subscriptionReminderRepoStub{subscriptions: []*entities.Subscription{failingSub, okSub}}
	notif := &subscriptionReminderNotificationStub{
		pushSyncErrFor: map[uuid.UUID]error{
			failingUser: errors.New("fcm failed"),
		},
	}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.Scanned)
	assert.Equal(t, 1, result.Notified)
	assert.Equal(t, 1, result.Failed)
	assert.Equal(t, []uuid.UUID{okSub.ID}, repo.markedReminderIDs)
	assert.Len(t, notif.calls, 2)
}

func TestSubscriptionReminderService_SendReminders_MarkErrorCountsAsFailed(t *testing.T) {
	user := uuid.New()
	sub := newReminderSubscription(user)

	repo := &subscriptionReminderRepoStub{
		subscriptions: []*entities.Subscription{sub},
		markErrFor:    map[uuid.UUID]error{sub.ID: errors.New("update failed")},
	}
	notif := &subscriptionReminderNotificationStub{}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.Scanned)
	assert.Equal(t, 0, result.Notified)
	assert.Equal(t, 1, result.Failed)
	assert.Len(t, notif.calls, 1)
	assert.Empty(t, repo.markedReminderIDs)
}

func TestSubscriptionReminderService_SendReminders_UsesCorrectDaysBefore(t *testing.T) {
	repo := &subscriptionReminderRepoStub{}
	notif := &subscriptionReminderNotificationStub{}

	svc := NewSubscriptionReminderService(repo, notif, &testLogger{})
	_, err := svc.SendReminders(context.Background())
	require.NoError(t, err)

	assert.Equal(t, 3, repo.lastDaysBefore, "v1 should request a T-3 window")
	assert.Equal(t, SubscriptionReminderDaysBefore, repo.lastDaysBefore)
}

func (n *subscriptionReminderNotificationStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *subscriptionReminderNotificationStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
