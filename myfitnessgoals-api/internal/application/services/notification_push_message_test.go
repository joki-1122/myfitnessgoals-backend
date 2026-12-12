package services

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

// recordingTokenRepo returns tokens and remembers which accounts were asked for.
type recordingTokenRepo struct {
	*stubAccountRepository
	tokens    []repositories.FcmTokenInfo
	requested []uuid.UUID
}

func (r *recordingTokenRepo) GetFcmTokensByIds(_ context.Context, ids []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	r.requested = append([]uuid.UUID(nil), ids...)
	return r.tokens, nil
}

func newPushMessageService(tokens []repositories.FcmTokenInfo, prefs *memoryNotificationStore) (*NotificationService, *notificationFirebaseMock, *recordingTokenRepo) {
	firebase := &notificationFirebaseMock{}
	repo := &recordingTokenRepo{stubAccountRepository: &stubAccountRepository{}, tokens: tokens}
	svc := &NotificationService{firebaseClient: firebase, accountRepo: repo, logger: &testLogger{}}
	if prefs != nil {
		svc.preferenceRepo = prefs
	}
	return svc, firebase, repo
}

func TestPushMessage_LocalizesFormatsAndCarriesDeepLink(t *testing.T) {
	require.NoError(t, localization.InitTranslations())
	svc, firebase, _ := newPushMessageService([]repositories.FcmTokenInfo{
		{Token: "en-token", DeviceLanguage: "en"},
		{Token: "hr-token", DeviceLanguage: "hr-HR"},
	}, nil)

	clientId := uuid.New()
	sent, err := svc.PushMessage(context.Background(), &interfaces.PushMessage{
		AccountIds:  uuid.UUIDs{uuid.New()},
		Type:        valueobjects.NotificationClientWorkoutCompleted,
		TitleKey:    localization.KeyClientWorkoutCompletedTitle,
		TitleArgs:   []interface{}{"Ana Horvat"},
		BodyKey:     localization.KeyClientWorkoutCompletedBody,
		BodyArgs:    []interface{}{"Leg day"},
		Action:      ActionOpenClient,
		Id:          &clientId,
		SyncTargets: []string{SyncWorkouts, SyncPrograms},
	})
	require.NoError(t, err)
	assert.Equal(t, 2, sent, "both devices accepted")
	require.Len(t, firebase.multicasts, 2)

	byToken := map[string]int{}
	for i, m := range firebase.multicasts {
		byToken[m.Tokens[0]] = i
	}
	en := firebase.multicasts[byToken["en-token"]]
	hr := firebase.multicasts[byToken["hr-token"]]

	assert.Equal(t, "Ana Horvat finished a workout", en.Notification.Title)
	assert.Equal(t, "“Leg day” is done. Tap to see how it went.", en.Notification.Body)
	assert.Equal(t, "Ana Horvat: trening završen", hr.Notification.Title)
	assert.Contains(t, hr.Notification.Body, "Leg day")

	assert.Equal(t, map[string]string{
		"action":      ActionOpenClient,
		"id":          clientId.String(),
		"type":        "client_workout_completed",
		"syncTargets": "sync_workouts,sync_programs",
	}, en.Data)
}

func TestPushMessage_WithoutArgsReturnsTemplateUnformatted(t *testing.T) {
	require.NoError(t, localization.InitTranslations())
	svc, firebase, _ := newPushMessageService([]repositories.FcmTokenInfo{{Token: "t", DeviceLanguage: "en"}}, nil)

	mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{uuid.New()},
		TitleKey:   localization.KeyPlanUpdatedTitle,
		BodyKey:    localization.KeyPlanUpdatedBodyGeneric,
		Action:     ActionOpenProgram,
	})

	require.Len(t, firebase.multicasts, 1)
	msg := firebase.multicasts[0]
	assert.Equal(t, "Your coach updated your plan", msg.Notification.Title)
	assert.Equal(t, "Tap to see what changed.", msg.Notification.Body)
	_, hasId := msg.Data["id"]
	_, hasType := msg.Data["type"]
	assert.False(t, hasId)
	assert.False(t, hasType)
}

func TestPushMessage_DropsRecipientsWhoTurnedTypeOff(t *testing.T) {
	prefs := newMemoryNotificationStore()
	optedOut, defaulted, optedIn := uuid.New(), uuid.New(), uuid.New()
	prefs.prefs[optedOut] = map[valueobjects.NotificationType]bool{valueobjects.NotificationClientMissedSession: false}
	prefs.prefs[optedIn] = map[valueobjects.NotificationType]bool{valueobjects.NotificationClientMissedSession: true}

	svc, _, repo := newPushMessageService([]repositories.FcmTokenInfo{{Token: "t"}}, prefs)
	mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{optedOut, defaulted, optedIn},
		Type:       valueobjects.NotificationClientMissedSession,
		TitleKey:   "k", BodyKey: "k", Action: ActionOpenClients,
	})

	assert.ElementsMatch(t, []uuid.UUID{defaulted, optedIn}, repo.requested)
}

func TestPushMessage_OptInTypeSkipsAccountsWithoutOverride(t *testing.T) {
	prefs := newMemoryNotificationStore()
	svc, firebase, repo := newPushMessageService([]repositories.FcmTokenInfo{{Token: "t"}}, prefs)

	mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{uuid.New()},
		Type:       valueobjects.NotificationInactiveClientsSummary,
		TitleKey:   "k", BodyKey: "k", Action: ActionOpenClients,
	})

	assert.Nil(t, repo.requested, "no tokens fetched when nobody is left")
	assert.Empty(t, firebase.multicasts)
}

func TestPushMessage_PreferenceErrorFallsBackToDefault(t *testing.T) {
	prefs := newMemoryNotificationStore()
	prefs.err = errFake
	svc, firebase, _ := newPushMessageService([]repositories.FcmTokenInfo{{Token: "t"}}, prefs)

	mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{uuid.New()},
		Type:       valueobjects.NotificationContractEnding,
		TitleKey:   "k", BodyKey: "k", Action: ActionOpenTrainingContract,
	})

	assert.Len(t, firebase.multicasts, 1, "contract_ending defaults to on")
}

func TestPushMessage_NoTokensIsNotAnError(t *testing.T) {
	svc, firebase, _ := newPushMessageService(nil, nil)
	mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{uuid.New()}, TitleKey: "k", BodyKey: "k", Action: ActionOpenClients,
	})
	assert.Empty(t, firebase.multicasts)
}

func TestEnabledRecipients(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	assert.Equal(t, uuid.UUIDs{a, b}, enabledRecipients(uuid.UUIDs{a, b}, true, nil))
	assert.Equal(t, uuid.UUIDs{b}, enabledRecipients(uuid.UUIDs{a, b}, true, map[uuid.UUID]bool{a: false}))
	assert.Equal(t, uuid.UUIDs{a}, enabledRecipients(uuid.UUIDs{a, b}, false, map[uuid.UUID]bool{a: true}))
}

// mustPush sends msg, requires no error and returns the delivered count.
func mustPush(t *testing.T, svc *NotificationService, msg *interfaces.PushMessage) int {
	t.Helper()
	sent, err := svc.PushMessage(context.Background(), msg)
	require.NoError(t, err)
	return sent
}

func TestPushMessage_ReportsZeroWhenNobodyIsLeftOrNoDevice(t *testing.T) {
	prefs := newMemoryNotificationStore()
	svc, _, _ := newPushMessageService([]repositories.FcmTokenInfo{{Token: "t"}}, prefs)
	assert.Equal(t, 0, mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{uuid.New()}, Type: valueobjects.NotificationInactiveClientsSummary,
		TitleKey: "k", BodyKey: "k", Action: ActionOpenClients,
	}), "opt-in type with no opt-in")

	svc, _, _ = newPushMessageService(nil, nil)
	assert.Equal(t, 0, mustPush(t, svc, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{uuid.New()}, TitleKey: "k", BodyKey: "k", Action: ActionOpenClients,
	}), "no device")
}
