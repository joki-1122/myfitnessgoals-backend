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
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

type measurementReminderAnalyticsRepoStub struct {
	clientIDs       []uuid.UUID
	err             error
	cutoff          time.Time
	markedClientIDs []uuid.UUID
	markedAt        time.Time
	markCallCount   int
	markErr         error
}

func (r *measurementReminderAnalyticsRepoStub) ListActiveContractClientIDsMissingBodyMeasurementSince(_ context.Context, cutoff time.Time) ([]uuid.UUID, error) {
	r.cutoff = cutoff
	if r.err != nil {
		return nil, r.err
	}
	return r.clientIDs, nil
}

func (r *measurementReminderAnalyticsRepoStub) MarkMeasurementReminderSent(_ context.Context, clientIDs []uuid.UUID, sentAt time.Time) error {
	r.markCallCount++
	r.markedClientIDs = append([]uuid.UUID(nil), clientIDs...)
	r.markedAt = sentAt
	return r.markErr
}

func (r *measurementReminderAnalyticsRepoStub) GetClientWorkouts(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time) ([]repositories.ClientWorkoutRow, error) {
	return nil, nil
}

func (r *measurementReminderAnalyticsRepoStub) GetClientHistorySummaryStats(_ context.Context, _ uuid.UUID, _, _ time.Time) (repositories.ClientHistorySummaryStats, error) {
	return repositories.ClientHistorySummaryStats{}, nil
}

func (r *measurementReminderAnalyticsRepoStub) GetClientExerciseRows(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time, _ []uuid.UUID) ([]repositories.ClientExerciseRow, error) {
	return nil, nil
}

func (r *measurementReminderAnalyticsRepoStub) GetClientSetRows(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time, _ []uuid.UUID) ([]repositories.ClientSetRow, error) {
	return nil, nil
}

func (r *measurementReminderAnalyticsRepoStub) CreateClientBodyMeasurement(_ context.Context, _ *entities.ClientBodyMeasurement) error {
	return nil
}

func (r *measurementReminderAnalyticsRepoStub) ListClientBodyMeasurements(_ context.Context, _ uuid.UUID, _, _ *time.Time, _ int) ([]entities.ClientBodyMeasurement, error) {
	return nil, nil
}

func (r *measurementReminderAnalyticsRepoStub) CreateClientReadinessEntry(_ context.Context, _ *entities.ClientReadinessEntry) error {
	return nil
}

func (r *measurementReminderAnalyticsRepoStub) ListClientReadinessEntries(_ context.Context, _ uuid.UUID, _, _ *time.Time, _ int) ([]entities.ClientReadinessEntry, error) {
	return nil, nil
}

func (r *measurementReminderAnalyticsRepoStub) CreateClientGoalPhase(_ context.Context, _ *entities.ClientGoalPhase) error {
	return nil
}

func (r *measurementReminderAnalyticsRepoStub) ListClientGoalPhases(_ context.Context, _ uuid.UUID, _ *time.Time) ([]entities.ClientGoalPhase, error) {
	return nil, nil
}

type measurementReminderNotificationStub struct {
	accountIDs   []uuid.UUID
	titleKey     string
	bodyKey      string
	syncTargets  []string
	pushSyncErr  error
	pushSyncCall int
}

func (n *measurementReminderNotificationStub) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}

func (n *measurementReminderNotificationStub) PushSync(_ context.Context, accountIDs uuid.UUIDs, titleKey, bodyKey string, syncTargets ...string) error {
	n.pushSyncCall++
	n.accountIDs = append([]uuid.UUID(nil), accountIDs...)
	n.titleKey = titleKey
	n.bodyKey = bodyKey
	n.syncTargets = append([]string(nil), syncTargets...)
	return n.pushSyncErr
}

func (n *measurementReminderNotificationStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *measurementReminderNotificationStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *measurementReminderNotificationStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *measurementReminderNotificationStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

func TestWeeklyMeasurementReminderService_SendReminders_NoEligibleClients(t *testing.T) {
	repo := &measurementReminderAnalyticsRepoStub{}
	notif := &measurementReminderNotificationStub{}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 0, result.ScannedClients)
	assert.Equal(t, 0, result.EligibleClients)
	assert.Equal(t, 0, result.NotifiedClients)
	assert.Equal(t, 0, notif.pushSyncCall)
	assert.False(t, repo.cutoff.IsZero())
}

func TestWeeklyMeasurementReminderService_SendReminders_EligibleClientsReceivePush(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	clientIDs := []uuid.UUID{uuid.New(), uuid.New()}
	repo := &measurementReminderAnalyticsRepoStub{clientIDs: clientIDs}
	notif := &measurementReminderNotificationStub{}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.ScannedClients)
	assert.Equal(t, 2, result.EligibleClients)
	assert.Equal(t, 2, result.NotifiedClients)
	assert.Equal(t, 1, notif.pushSyncCall)
	assert.Equal(t, clientIDs, notif.accountIDs)
	assert.Equal(t, localization.KeyMeasurementReminderTitle, notif.titleKey)
	assert.Equal(t, localization.KeyMeasurementReminderBody, notif.bodyKey)
	assert.Equal(t, []string{SyncClients}, notif.syncTargets)
}

func TestWeeklyMeasurementReminderService_SendReminders_RecentMeasurementsAlreadyExcludedByRepository(t *testing.T) {
	clientWithoutRecentMeasurement := uuid.New()
	repo := &measurementReminderAnalyticsRepoStub{clientIDs: []uuid.UUID{clientWithoutRecentMeasurement}}
	notif := &measurementReminderNotificationStub{}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.EligibleClients)
	assert.Equal(t, []uuid.UUID{clientWithoutRecentMeasurement}, notif.accountIDs)
}

func TestWeeklyMeasurementReminderService_SendReminders_RepositoryError(t *testing.T) {
	repo := &measurementReminderAnalyticsRepoStub{err: errors.New("db failed")}
	notif := &measurementReminderNotificationStub{}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 0, notif.pushSyncCall)
}

func TestWeeklyMeasurementReminderService_SendReminders_PushFailureDoesNotFailCronRun(t *testing.T) {
	repo := &measurementReminderAnalyticsRepoStub{clientIDs: []uuid.UUID{uuid.New()}}
	notif := &measurementReminderNotificationStub{pushSyncErr: errors.New("fcm failed")}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.EligibleClients)
	assert.Equal(t, 0, result.NotifiedClients)
	assert.Equal(t, 1, notif.pushSyncCall)
	assert.Equal(t, 0, repo.markCallCount, "must not mark reminders sent when push failed")
}

func TestWeeklyMeasurementReminderService_SendReminders_MarksRemindersAfterSuccessfulPush(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	clientIDs := []uuid.UUID{uuid.New(), uuid.New()}
	repo := &measurementReminderAnalyticsRepoStub{clientIDs: clientIDs}
	notif := &measurementReminderNotificationStub{}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	before := time.Now().UTC()
	result, err := svc.SendReminders(context.Background())
	after := time.Now().UTC()

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.NotifiedClients)
	assert.Equal(t, 1, repo.markCallCount, "must mark reminders sent exactly once per cron run")
	assert.Equal(t, clientIDs, repo.markedClientIDs)
	assert.True(t, !repo.markedAt.Before(before) && !repo.markedAt.After(after),
		"sentAt must be the wall-clock time of the push")
}

func TestWeeklyMeasurementReminderService_SendReminders_MarkFailureDoesNotFailCronRun(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	clientIDs := []uuid.UUID{uuid.New()}
	repo := &measurementReminderAnalyticsRepoStub{
		clientIDs: clientIDs,
		markErr:   errors.New("db unavailable"),
	}
	notif := &measurementReminderNotificationStub{}

	svc := NewWeeklyMeasurementReminderService(repo, notif, &testLogger{})
	result, err := svc.SendReminders(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.NotifiedClients, "push already succeeded so the run is not failed by a downstream mark error")
	assert.Equal(t, 1, repo.markCallCount)
}

func (n *measurementReminderNotificationStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *measurementReminderNotificationStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
