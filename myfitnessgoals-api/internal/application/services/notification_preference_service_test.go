package services

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func newPreferenceService(userType string) (*NotificationPreferenceService, *memoryNotificationStore, *pushRecorder, uuid.UUID) {
	store := newMemoryNotificationStore()
	notif := &pushRecorder{}
	userId := uuid.New()
	current := &currentUserStub{user: &shared.CurrentUser{Id: userId, Type: userType}}
	return NewNotificationPreferenceService(store, notif, current, &testLogger{}), store, notif, userId
}

func TestNotificationPreferenceService_Get_TrainerDefaults(t *testing.T) {
	svc, _, _, _ := newPreferenceService(entities.TrainerAccount)

	prefs, err := svc.Get(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []dtos.NotificationPreferenceDto{
		{Type: "client_workout_completed", Enabled: true},
		{Type: "client_missed_session", Enabled: true},
		{Type: "inactive_clients_summary", Enabled: false},
		{Type: "contract_ending", Enabled: true},
	}, prefs)
}

func TestNotificationPreferenceService_Get_ClientAppliesOverrides(t *testing.T) {
	svc, store, _, userId := newPreferenceService(entities.ClientAccount)
	store.prefs[userId] = map[valueobjects.NotificationType]bool{valueobjects.NotificationPlanUpdated: false}

	prefs, err := svc.Get(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []dtos.NotificationPreferenceDto{
		{Type: "plan_updated", Enabled: false},
		{Type: "contract_ending", Enabled: true},
	}, prefs)
}

func TestNotificationPreferenceService_Update_StoresAndSyncsOtherDevices(t *testing.T) {
	svc, store, notif, userId := newPreferenceService(entities.TrainerAccount)

	prefs, err := svc.Update(context.Background(), &commands.UpdateNotificationPreferencesCommand{
		Values: map[string]bool{"inactive_clients_summary": true, "client_workout_completed": false},
	})
	require.NoError(t, err)

	assert.True(t, store.prefs[userId][valueobjects.NotificationInactiveClientsSummary])
	assert.False(t, store.prefs[userId][valueobjects.NotificationClientWorkoutCompleted])
	assert.Contains(t, prefs, dtos.NotificationPreferenceDto{Type: "inactive_clients_summary", Enabled: true})
	assert.Contains(t, prefs, dtos.NotificationPreferenceDto{Type: "client_workout_completed", Enabled: false})

	require.Len(t, notif.silent, 1)
	assert.Equal(t, uuid.UUIDs{userId}, notif.silent[0].accountIds)
	assert.Equal(t, []string{SyncNotificationPreferences}, notif.silent[0].targets)
}

func TestNotificationPreferenceService_Update_RejectsTypeOfOtherRole(t *testing.T) {
	svc, store, notif, _ := newPreferenceService(entities.ClientAccount)

	_, err := svc.Update(context.Background(), &commands.UpdateNotificationPreferencesCommand{
		Values: map[string]bool{"client_missed_session": false},
	})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ValidationError, appErr.Type)
	assert.Empty(t, store.prefs)
	assert.Empty(t, notif.silent)
}

func TestNotificationPreferenceService_Update_RequiresValues(t *testing.T) {
	svc, _, _, _ := newPreferenceService(entities.TrainerAccount)

	_, err := svc.Update(context.Background(), &commands.UpdateNotificationPreferencesCommand{})

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ValidationError, appErr.Type)
}

func TestNotificationPreferenceService_RepositoryErrors(t *testing.T) {
	svc, store, _, _ := newPreferenceService(entities.TrainerAccount)
	store.err = errFake

	_, err := svc.Get(context.Background())
	require.Error(t, err)

	_, err = svc.Update(context.Background(), &commands.UpdateNotificationPreferencesCommand{
		Values: map[string]bool{"contract_ending": false},
	})
	require.Error(t, err)
}

func TestNotificationPreferenceService_CurrentUserError(t *testing.T) {
	store := newMemoryNotificationStore()
	svc := NewNotificationPreferenceService(store, &pushRecorder{}, &currentUserStub{getErr: errFake}, &testLogger{})

	_, err := svc.Get(context.Background())
	require.ErrorIs(t, err, errFake)
	_, err = svc.Update(context.Background(), &commands.UpdateNotificationPreferencesCommand{Values: map[string]bool{"x": true}})
	require.ErrorIs(t, err, errFake)
}
