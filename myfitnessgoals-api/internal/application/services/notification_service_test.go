package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"firebase.google.com/go/v4/messaging"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

type notificationFirebaseMock struct {
	multicasts []*messaging.MulticastMessage
}

func (m *notificationFirebaseMock) SendNotification(_ context.Context, _ *messaging.Message) error {
	return nil
}

func (m *notificationFirebaseMock) SendEach(_ context.Context, _ []*messaging.Message) (*messaging.BatchResponse, error) {
	return &messaging.BatchResponse{}, nil
}

func (m *notificationFirebaseMock) SendEachForMulticast(_ context.Context, message *messaging.MulticastMessage) (*messaging.BatchResponse, error) {
	copyData := make(map[string]string, len(message.Data))
	for k, v := range message.Data {
		copyData[k] = v
	}

	copyMsg := &messaging.MulticastMessage{
		Tokens: append([]string(nil), message.Tokens...),
		Data:   copyData,
	}

	copyMsg.APNS = cloneAPNSConfig(message.APNS)

	if message.Notification != nil {
		copyMsg.Notification = &messaging.Notification{
			Title: message.Notification.Title,
			Body:  message.Notification.Body,
		}
	}

	m.multicasts = append(m.multicasts, copyMsg)

	responses := make([]*messaging.SendResponse, len(message.Tokens))
	for i := range responses {
		responses[i] = &messaging.SendResponse{Success: true}
	}

	return &messaging.BatchResponse{
		SuccessCount: len(message.Tokens),
		Responses:    responses,
	}, nil
}

func cloneAPNSConfig(src *messaging.APNSConfig) *messaging.APNSConfig {
	if src == nil {
		return nil
	}

	return &messaging.APNSConfig{
		Headers:           cloneStringMap(src.Headers),
		Payload:           cloneAPNSPayload(src.Payload),
		FCMOptions:        cloneAPNSFCMOptions(src.FCMOptions),
		LiveActivityToken: src.LiveActivityToken,
	}
}

func cloneAPNSPayload(src *messaging.APNSPayload) *messaging.APNSPayload {
	if src == nil {
		return nil
	}

	return &messaging.APNSPayload{
		Aps:        cloneAps(src.Aps),
		CustomData: cloneCustomDataMap(src.CustomData),
	}
}

func cloneAPNSFCMOptions(src *messaging.APNSFCMOptions) *messaging.APNSFCMOptions {
	if src == nil {
		return nil
	}

	clone := *src
	return &clone
}

func cloneAps(src *messaging.Aps) *messaging.Aps {
	if src == nil {
		return nil
	}

	return &messaging.Aps{
		AlertString:      src.AlertString,
		Alert:            cloneApsAlert(src.Alert),
		Badge:            cloneIntPointer(src.Badge),
		Sound:            src.Sound,
		CriticalSound:    cloneCriticalSound(src.CriticalSound),
		ContentAvailable: src.ContentAvailable,
		MutableContent:   src.MutableContent,
		Category:         src.Category,
		ThreadID:         src.ThreadID,
		CustomData:       cloneCustomDataMap(src.CustomData),
	}
}

func cloneApsAlert(src *messaging.ApsAlert) *messaging.ApsAlert {
	if src == nil {
		return nil
	}

	clone := *src
	clone.LocArgs = cloneStringSlice(src.LocArgs)
	clone.TitleLocArgs = cloneStringSlice(src.TitleLocArgs)
	clone.SubTitleLocArgs = cloneStringSlice(src.SubTitleLocArgs)
	return &clone
}

func cloneCriticalSound(src *messaging.CriticalSound) *messaging.CriticalSound {
	if src == nil {
		return nil
	}

	clone := *src
	return &clone
}

func cloneIntPointer(src *int) *int {
	if src == nil {
		return nil
	}

	value := *src
	return &value
}

func cloneStringMap(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}

	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneCustomDataMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return nil
	}

	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneStringSlice(src []string) []string {
	if src == nil {
		return nil
	}

	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}

type notificationAccountRepo struct {
	*stubAccountRepository
	tokens []repositories.FcmTokenInfo
}

func (r *notificationAccountRepo) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return r.tokens, nil
}

func TestPushSyncWithIdTemplate_LocalizesAndFormatsBodyByLanguage(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens: []repositories.FcmTokenInfo{
			{Token: "en-token", DeviceLanguage: "en"},
			{Token: "hr-token", DeviceLanguage: "hr"},
		},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	syncID := uuid.New()
	err := svc.PushSyncWithIdTemplate(
		context.Background(),
		uuid.UUIDs{uuid.New(), uuid.New()},
		localization.KeyRoutineAssignedTitle,
		localization.KeyRoutineAssignedBodyWithTrainerName,
		syncID,
		SyncRoutines,
		"John Doe",
	)
	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 2)

	seenTokens := map[string]bool{}
	for _, msg := range firebase.multicasts {
		require.Len(t, msg.Tokens, 1)
		token := msg.Tokens[0]
		seenTokens[token] = true

		assert.Equal(t, "sync", msg.Data["action"])
		assert.Equal(t, SyncRoutines, msg.Data["syncTargets"])
		assert.Equal(t, syncID.String(), msg.Data["id"])
		require.NotNil(t, msg.Notification)
		assert.NotContains(t, msg.Notification.Body, "%!")

		switch token {
		case "en-token":
			assert.Equal(t, "New routine assigned!", msg.Notification.Title)
			assert.Equal(t, "John Doe assigned you a new routine", msg.Notification.Body)
		case "hr-token":
			assert.Equal(t, "Nova rutina dodijeljena!", msg.Notification.Title)
			assert.Equal(t, "John Doe vam je dodijelio novu rutinu", msg.Notification.Body)
		default:
			t.Fatalf("unexpected token in multicast: %s", token)
		}
	}

	assert.True(t, seenTokens["en-token"])
	assert.True(t, seenTokens["hr-token"])
}

func TestPushSyncWithIdTemplate_NormalizesStoredDeviceLanguageBeforeTranslation(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens: []repositories.FcmTokenInfo{
			{Token: "hr-token", DeviceLanguage: "HR"},
		},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.PushSyncWithIdTemplate(
		context.Background(),
		uuid.UUIDs{uuid.New()},
		localization.KeyRoutineAssignedTitle,
		localization.KeyRoutineAssignedBodyWithTrainerName,
		uuid.New(),
		SyncRoutines,
		"John Doe",
	)
	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 1)
	require.NotNil(t, firebase.multicasts[0].Notification)
	assert.Equal(t, "Nova rutina dodijeljena!", firebase.multicasts[0].Notification.Title)
	assert.Equal(t, "John Doe vam je dodijelio novu rutinu", firebase.multicasts[0].Notification.Body)
}

func TestPushSyncWithIdTemplate_DoesNotLeakFormattingErrors(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "en-token", DeviceLanguage: "en"}},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.PushSyncWithIdTemplate(
		context.Background(),
		uuid.UUIDs{uuid.New()},
		localization.KeyRoutineAssignedTitle,
		localization.KeyRoutineAssignedBodyWithTrainerName,
		uuid.New(),
		SyncRoutines,
		"Ana Trainer",
	)
	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 1)
	assert.False(t, strings.Contains(firebase.multicasts[0].Notification.Body, "%!"))
}

// --- Tests for SilentSync ---

func TestSilentSync_SendsDataMessageToFCM(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens: []repositories.FcmTokenInfo{
			{Token: "token-1", DeviceLanguage: "en"},
			{Token: "token-2", DeviceLanguage: "en"},
		},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.SilentSync(context.Background(), uuid.UUIDs{uuid.New(), uuid.New()}, SyncRoutines)

	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 1)
	assert.Equal(t, "sync", firebase.multicasts[0].Data["action"])
	assert.Equal(t, SyncRoutines, firebase.multicasts[0].Data["syncTargets"])
	assert.Len(t, firebase.multicasts[0].Tokens, 2)
	// Silent notifications should have APNS content-available
	require.NotNil(t, firebase.multicasts[0].APNS)
	require.NotNil(t, firebase.multicasts[0].APNS.Payload)
	require.NotNil(t, firebase.multicasts[0].APNS.Payload.Aps)
	assert.True(t, firebase.multicasts[0].APNS.Payload.Aps.ContentAvailable)
	// Apple requires these headers for background pushes (#360).
	assert.Equal(t, "background", firebase.multicasts[0].APNS.Headers["apns-push-type"])
	assert.Equal(t, "5", firebase.multicasts[0].APNS.Headers["apns-priority"])
	// Silent notifications should NOT have a Notification field
	assert.Nil(t, firebase.multicasts[0].Notification)
}

func TestSilentSync_NoTokens_ReturnsNil(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                nil,
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.SilentSync(context.Background(), uuid.UUIDs{uuid.New()}, SyncRoutines)

	require.NoError(t, err)
	assert.Len(t, firebase.multicasts, 0)
}

func TestSilentSync_EmptyAccountIds_ReturnsNil(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "t1"}},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.SilentSync(context.Background(), uuid.UUIDs{}, SyncRoutines)

	require.NoError(t, err)
	assert.Len(t, firebase.multicasts, 0)
}

// --- Tests for PushSync ---

func TestPushSync_SendsLocalizedMessageByLanguage(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens: []repositories.FcmTokenInfo{
			{Token: "en-token", DeviceLanguage: "en"},
			{Token: "hr-token", DeviceLanguage: "hr"},
		},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.PushSync(context.Background(), uuid.UUIDs{uuid.New(), uuid.New()},
		localization.KeyRoutineAssignedTitle, localization.KeyRoutineAssignedBody, SyncRoutines)

	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 2)
	// Verify each message has a notification (not silent)
	for _, msg := range firebase.multicasts {
		require.NotNil(t, msg.Notification)
		assert.NotEmpty(t, msg.Notification.Title)
		assert.NotEmpty(t, msg.Notification.Body)
	}
}

func TestPushSync_NoTokens_ReturnsNil(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                nil,
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.PushSync(context.Background(), uuid.UUIDs{uuid.New()}, "key", "key", SyncRoutines)

	require.NoError(t, err)
	assert.Len(t, firebase.multicasts, 0)
}

// --- Tests for PushSyncWithId ---

func TestPushSyncWithId_IncludesIdInData(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "en-token", DeviceLanguage: "en"}},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	syncID := uuid.New()
	err := svc.PushSyncWithId(context.Background(), uuid.UUIDs{uuid.New()},
		"title_key", "body_key", syncID, SyncRoutines)

	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 1)
	assert.Equal(t, syncID.String(), firebase.multicasts[0].Data["id"])
	assert.Equal(t, SyncRoutines, firebase.multicasts[0].Data["syncTargets"])
}

func TestPushSyncWithId_NoTokens_ReturnsNil(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                nil,
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.PushSyncWithId(context.Background(), uuid.UUIDs{uuid.New()},
		"title", "body", uuid.New(), SyncRoutines)

	require.NoError(t, err)
	assert.Len(t, firebase.multicasts, 0)
}

// --- Tests for PushSyncWithIdFormatted ---

func TestPushSyncWithIdFormatted_UsesProvidedBody(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "en-token", DeviceLanguage: "en"}},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	syncID := uuid.New()
	err := svc.PushSyncWithIdFormatted(context.Background(), uuid.UUIDs{uuid.New()},
		"Custom Title", "Custom Body", "", syncID, SyncRoutines)

	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 1)
	assert.Equal(t, "Custom Title", firebase.multicasts[0].Notification.Title)
	assert.Equal(t, "Custom Body", firebase.multicasts[0].Notification.Body)
	assert.Equal(t, syncID.String(), firebase.multicasts[0].Data["id"])
}

func TestPushSyncWithIdFormatted_NoTokens_ReturnsNil(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                nil,
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.PushSyncWithIdFormatted(context.Background(), uuid.UUIDs{uuid.New()},
		"Title", "Body", "key", uuid.New(), SyncRoutines)

	require.NoError(t, err)
	assert.Len(t, firebase.multicasts, 0)
}

// --- Tests for LogoutSync ---

func TestLogoutSync_SendsLogoutAction(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "token-1", DeviceLanguage: "en"}},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.LogoutSync(context.Background(), uuid.UUIDs{uuid.New()})

	require.NoError(t, err)
	require.Len(t, firebase.multicasts, 1)
	assert.Equal(t, "logout", firebase.multicasts[0].Data["action"])
	assert.Len(t, firebase.multicasts[0].Tokens, 1)
	// Logout is a silent push too: Apple requires apns-push-type background
	// with priority 5 (priority 10 is rejected for background pushes) (#360).
	require.NotNil(t, firebase.multicasts[0].APNS)
	assert.True(t, firebase.multicasts[0].APNS.Payload.Aps.ContentAvailable)
	assert.Equal(t, "background", firebase.multicasts[0].APNS.Headers["apns-push-type"])
	assert.Equal(t, "5", firebase.multicasts[0].APNS.Headers["apns-priority"])
	assert.Nil(t, firebase.multicasts[0].Notification)
}

// Visible pushes keep Firebase's default (alert) and get no background headers.
func TestPushSync_VisiblePushHasNoBackgroundHeaders(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "token-1", DeviceLanguage: "en"}},
	}
	svc := &NotificationService{firebaseClient: firebase, accountRepo: repo, logger: &testLogger{}}

	require.NoError(t, svc.PushSync(context.Background(), uuid.UUIDs{uuid.New()}, "k", "k", SyncRoutines))

	require.Len(t, firebase.multicasts, 1)
	require.NotNil(t, firebase.multicasts[0].Notification)
	assert.Nil(t, firebase.multicasts[0].APNS)
}

func TestSilentAPNSConfig(t *testing.T) {
	cfg := silentAPNSConfig()
	assert.Equal(t, map[string]string{"apns-push-type": "background", "apns-priority": "5"}, cfg.Headers)
	assert.True(t, cfg.Payload.Aps.ContentAvailable)
	assert.NotSame(t, cfg, silentAPNSConfig(), "each push gets its own config")
}

func TestLogoutSync_NoTokens_ReturnsNil(t *testing.T) {
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                nil,
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.LogoutSync(context.Background(), uuid.UUIDs{uuid.New()})

	require.NoError(t, err)
	assert.Len(t, firebase.multicasts, 0)
}

// --- Tests for logPartialFailures ---

func TestLogPartialFailures_WithFailures(t *testing.T) {
	firebaseWithPartial := &notificationFirebasePartialMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "token-1", DeviceLanguage: "en"}, {Token: "token-2", DeviceLanguage: "en"}},
	}

	svc := &NotificationService{
		firebaseClient: firebaseWithPartial,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.SilentSync(context.Background(), uuid.UUIDs{uuid.New()}, SyncRoutines)

	// Should still succeed even with partial failures
	assert.NoError(t, err)
}

func TestLogPartialFailures_NilResponse(t *testing.T) {
	// Test that nil response doesn't panic
	firebase := &notificationFirebaseMock{}
	repo := &notificationAccountRepo{
		stubAccountRepository: &stubAccountRepository{},
		tokens:                []repositories.FcmTokenInfo{{Token: "token-1", DeviceLanguage: "en"}},
	}

	svc := &NotificationService{
		firebaseClient: firebase,
		accountRepo:    repo,
		logger:         &testLogger{},
	}

	err := svc.SilentSync(context.Background(), uuid.UUIDs{uuid.New()}, SyncRoutines)
	require.NoError(t, err)
}

// --- Tests for isFcmTokensNotFound ---

func TestIsFcmTokensNotFound_WithNotFoundError(t *testing.T) {
	appErr := apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "no_fcm_tokens")
	assert.True(t, isFcmTokensNotFound(appErr))
}

func TestIsFcmTokensNotFound_WithOtherError(t *testing.T) {
	assert.False(t, isFcmTokensNotFound(errors.New("database error")))
}

func TestIsFcmTokensNotFound_WithNilError(t *testing.T) {
	assert.False(t, isFcmTokensNotFound(nil))
}

// --- Helper stubs ---

type notificationFirebasePartialMock struct{}

func (m *notificationFirebasePartialMock) SendNotification(_ context.Context, _ *messaging.Message) error {
	return nil
}

func (m *notificationFirebasePartialMock) SendEach(_ context.Context, _ []*messaging.Message) (*messaging.BatchResponse, error) {
	return &messaging.BatchResponse{}, nil
}

func (m *notificationFirebasePartialMock) SendEachForMulticast(_ context.Context, _ *messaging.MulticastMessage) (*messaging.BatchResponse, error) {
	return &messaging.BatchResponse{
		SuccessCount: 1,
		FailureCount: 1,
		Responses: []*messaging.SendResponse{
			{Success: true},
			{Success: false, Error: errors.New("token not registered")},
		},
	}, nil
}
