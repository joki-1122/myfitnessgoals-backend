package services

import (
	"context"
	stderrors "errors"
	"fmt"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/firebasehandler"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
	"strings"

	"firebase.google.com/go/v4/messaging"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	SyncClients           string = "sync_clients"
	SyncTrainers          string = "sync_trainers"
	SyncTrainingContracts string = "sync_training_contracts"
	SyncMessages          string = "sync_messages"
	SyncEmailTemplates    string = "sync_email_templates"
	SyncRoutines          string = "sync_routines"
	SyncPrograms          string = "sync_programs"
	SyncWorkouts          string = "sync_workouts"
	SyncExercises         string = "sync_exercises"
	SyncSets              string = "sync_sets"
	SyncPersonalRecords   string = "sync_personal_records"
	// SyncNotificationPreferences tells the user's other devices to re-fetch
	// GET /api/v1/notification-preferences.
	SyncNotificationPreferences string = "sync_notification_preferences"
)

// Push notification actions. The mobile app branches on the "action" data key to
// decide how to handle a tap: ActionSync triggers a background data sync only,
// while a dedicated action (e.g. ActionPortfolioActivation) drives deep-link
// navigation to a specific flow.
const (
	ActionSync                string = "sync"
	ActionPortfolioActivation string = "portfolio_activation"
)

type NotificationService struct {
	firebaseClient firebasehandler.Firebase
	accountRepo    repositories.AccountRepository
	preferenceRepo repositories.NotificationPreferenceRepository
	logger         logging.UnifiedLogger
}

func normalizeNotificationLanguage(lang string) string {
	lang = strings.TrimSpace(strings.ToLower(lang))
	if len(lang) >= 2 && lang[:2] == "hr" {
		return "hr"
	}
	return "en"
}

func NewNotification(
	fc firebasehandler.Firebase,
	ar repositories.AccountRepository,
	pr repositories.NotificationPreferenceRepository,
	logger logging.UnifiedLogger,
) interfaces.NotificationService {
	return &NotificationService{
		firebaseClient: fc,
		accountRepo:    ar,
		preferenceRepo: pr,
		logger:         logger,
	}
}

func (ns *NotificationService) SilentSync(ctx context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	fcmTokenInfos, err := fetchFcmTokens(ctx, accountIds, ns.accountRepo)
	if err != nil {
		if isFcmTokensNotFound(err) {
			ns.logger.DebugContext(ctx, "SilentSync: no FCM tokens, skipping mobile push")
		} else {
			ns.logger.ErrorContext(ctx, "SilentSync: failed to fetch FCM tokens", zap.Error(err))
		}
		return nil
	}

	data := map[string]string{
		"action":      "sync",
		"syncTargets": strings.Join(syncTargets, ","),
	}

	// Silent sync doesn't need language batching (no notification text)
	// But we still batch all tokens into one multicast for efficiency
	tokens := make([]string, len(fcmTokenInfos))
	for i, info := range fcmTokenInfos {
		tokens[i] = info.Token
	}

	multicastMsg := &messaging.MulticastMessage{
		Tokens: tokens,
		Data:   data,
		APNS:   silentAPNSConfig(),
	}

	response, err := ns.firebaseClient.SendEachForMulticast(ctx, multicastMsg)
	if err != nil {
		return err
	}

	ns.logPartialFailures(ctx, response, tokens)
	return nil
}

// PushSync sends a translated push whose tap triggers a background data sync.
func (ns *NotificationService) PushSync(
	ctx context.Context,
	accountIds uuid.UUIDs,
	titleKey, bodyKey string,
	syncTargets ...string) error {

	return ns.PushAction(ctx, accountIds, titleKey, bodyKey, ActionSync, syncTargets...)
}

// PushAction sends a translated push carrying a caller-chosen "action" data key.
// The mobile app branches on that action: ActionSync only re-syncs data, whereas
// a dedicated action drives deep-link navigation to a specific flow. syncTargets
// is preserved so the background data sync still runs alongside the navigation.
func (ns *NotificationService) PushAction(
	ctx context.Context,
	accountIds uuid.UUIDs,
	titleKey, bodyKey, action string,
	syncTargets ...string) error {

	data := map[string]string{
		"action":      action,
		"syncTargets": strings.Join(syncTargets, ","),
	}
	_, err := ns.sendVisible(ctx, "PushAction", accountIds, data, func(lang string) (string, string) {
		return localization.Translate(lang, titleKey), localization.Translate(lang, bodyKey)
	})
	return err
}

func (ns *NotificationService) PushSyncWithId(ctx context.Context, accountIds uuid.UUIDs, titleKey, bodyKey string, id uuid.UUID, syncTarget string) error {
	_, err := ns.sendVisible(ctx, "PushSyncWithId", accountIds, syncDataWithId(syncTarget, id), func(lang string) (string, string) {
		return localization.Translate(lang, titleKey), localization.Translate(lang, bodyKey)
	})
	return err
}

func (ns *NotificationService) PushSyncWithIdTemplate(
	ctx context.Context,
	accountIds uuid.UUIDs,
	titleKey, bodyKey string,
	id uuid.UUID,
	syncTarget string,
	bodyArgs ...interface{},
) error {
	_, err := ns.sendVisible(ctx, "PushSyncWithIdTemplate", accountIds, syncDataWithId(syncTarget, id), func(lang string) (string, string) {
		return localization.Translate(lang, titleKey), fmt.Sprintf(localization.Translate(lang, bodyKey), bodyArgs...)
	})
	return err
}

func (ns *NotificationService) PushSyncWithIdFormatted(ctx context.Context, accountIds uuid.UUIDs, title, body, bodyKey string, id uuid.UUID, syncTarget string) error {
	_, err := ns.sendVisible(ctx, "PushSyncWithIdFormatted", accountIds, syncDataWithId(syncTarget, id), func(lang string) (string, string) {
		if bodyKey != "" {
			return title, localization.Translate(lang, bodyKey)
		}
		return title, body
	})
	return err
}

func fetchFcmTokens(ctx context.Context, accountIds uuid.UUIDs, accountRepo repositories.AccountRepository) ([]repositories.FcmTokenInfo, error) {
	if len(accountIds) == 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "account_ids_required", map[string]interface{}{"field": "accountIds"})
	}

	fcmTokenInfos, err := accountRepo.GetFcmTokensByIds(ctx, accountIds)
	if err != nil {
		return nil, err
	}

	if len(fcmTokenInfos) == 0 {
		return nil, errors.NewNotFoundError(errors.ErrAccountNotFound, "no_fcm_tokens")
	}

	return fcmTokenInfos, nil
}

// isFcmTokensNotFound returns true when fetchFcmTokens found no tokens (expected for web-only users).
// Returns false for real errors (e.g. DB failures) so callers can log them at the appropriate level.
func isFcmTokensNotFound(err error) bool {
	var appErr *errors.AppError
	return stderrors.As(err, &appErr) && appErr.Type == errors.NotFoundError
}

func syncDataWithId(syncTarget string, id uuid.UUID) map[string]string {
	return map[string]string{
		"action":      ActionSync,
		"syncTargets": syncTarget,
		"id":          id.String(),
	}
}

// sendVisible is the one FCM send loop behind every visible push: it fetches
// the recipients' tokens, groups them by device language, renders title and
// body per language and sends one multicast per language. Missing tokens are
// not an error (web-only users). It returns how many tokens FCM accepted.
func (ns *NotificationService) sendVisible(
	ctx context.Context,
	method string,
	accountIds uuid.UUIDs,
	data map[string]string,
	render func(lang string) (title, body string),
) (int, error) {
	fcmTokenInfos, err := fetchFcmTokens(ctx, accountIds, ns.accountRepo)
	if err != nil {
		if isFcmTokensNotFound(err) {
			ns.logger.DebugContext(ctx, method+": no FCM tokens, skipping mobile push")
		} else {
			ns.logger.ErrorContext(ctx, method+": failed to fetch FCM tokens", zap.Error(err))
		}
		return 0, nil
	}

	tokensByLang := make(map[string][]string)
	for _, info := range fcmTokenInfos {
		lang := normalizeNotificationLanguage(info.DeviceLanguage)
		tokensByLang[lang] = append(tokensByLang[lang], info.Token)
	}

	sent := 0
	for lang, tokens := range tokensByLang {
		title, body := render(lang)
		response, err := ns.firebaseClient.SendEachForMulticast(ctx, &messaging.MulticastMessage{
			Tokens:       tokens,
			Data:         data,
			Notification: &messaging.Notification{Title: title, Body: body},
		})
		if err != nil {
			return sent, err
		}
		if response != nil {
			sent += response.SuccessCount
		}
		ns.logPartialFailures(ctx, response, tokens)
	}

	return sent, nil
}

func (ns *NotificationService) LogoutSync(ctx context.Context, accountIds uuid.UUIDs) error {
	fcmTokenInfos, err := fetchFcmTokens(ctx, accountIds, ns.accountRepo)
	if err != nil {
		ns.logger.WarnContext(ctx, "No FCM tokens for logout sync — skipping",
			zap.Error(err))
		return nil
	}

	tokens := make([]string, len(fcmTokenInfos))
	for i, info := range fcmTokenInfos {
		tokens[i] = info.Token
	}

	multicastMsg := &messaging.MulticastMessage{
		Tokens: tokens,
		Data: map[string]string{
			"action": "logout",
		},
		APNS: silentAPNSConfig(),
	}

	response, err := ns.firebaseClient.SendEachForMulticast(ctx, multicastMsg)
	if err != nil {
		ns.logger.WarnContext(ctx, "Failed to send logout sync — continuing with cleanup",
			zap.Error(err))
		return nil
	}

	ns.logPartialFailures(ctx, response, tokens)
	return nil
}

// silentAPNSConfig is the iOS config for background (silent) pushes: no alert,
// content-available so the app wakes up to sync, and the headers Apple requires
// for background pushes. Without apns-push-type: background, iOS may delay or
// drop the push, and silent pushes are the only way data stays fresh for users
// who declined notification permission. Background pushes must use priority 5
// (Apple rejects priority 10 for them).
func silentAPNSConfig() *messaging.APNSConfig {
	return &messaging.APNSConfig{
		Payload: &messaging.APNSPayload{
			Aps: &messaging.Aps{
				ContentAvailable: true,
			},
		},
		Headers: map[string]string{
			"apns-push-type": "background",
			"apns-priority":  "5",
		},
	}
}

func (ns *NotificationService) logPartialFailures(ctx context.Context, response *messaging.BatchResponse, tokens []string) {
	if response == nil || response.FailureCount == 0 {
		return
	}

	ns.logger.WarnContext(ctx, "FCM partial failures",
		zap.Int("success_count", response.SuccessCount),
		zap.Int("failure_count", response.FailureCount),
	)

	for i, r := range response.Responses {
		if !r.Success && i < len(tokens) {
			ns.logger.WarnContext(ctx, "FCM token delivery failed",
				zap.String("token_prefix", tokens[i][:min(10, len(tokens[i]))]),
				zap.Error(r.Error),
			)
		}
	}
}
