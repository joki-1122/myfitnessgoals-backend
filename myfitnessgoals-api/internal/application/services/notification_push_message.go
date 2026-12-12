package services

import (
	"context"
	"fmt"
	"strings"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/infrastructure/localization"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Deep-link actions carried in the "action" data key of a visible push. The
// app opens the screen named by the action; "id" (when present) is the item.
// Unknown actions must fall back to ActionSync behaviour (re-sync only).
const (
	ActionOpenClient           string = "open_client"            // id = client account id
	ActionOpenClients          string = "open_clients"           // no id: trainer's client list
	ActionOpenProgram          string = "open_program"           // id = client's program copy id
	ActionOpenRoutine          string = "open_routine"           // id = routine id
	ActionOpenTrainingContract string = "open_training_contract" // id = training contract id
)

// PushMessage sends a visible push with a deep-link action and returns how
// many devices FCM accepted it for (0 when every recipient turned the type
// off or has no device). Delivery problems never fail the caller's operation:
// missing tokens are skipped and a preference lookup error falls back to the
// type's default. Only an FCM request failure is returned as an error.
func (ns *NotificationService) PushMessage(ctx context.Context, msg *interfaces.PushMessage) (int, error) {
	accountIds := ns.filterByPreference(ctx, msg)
	if len(accountIds) == 0 {
		return 0, nil
	}

	data := map[string]string{
		"action":      msg.Action,
		"syncTargets": strings.Join(msg.SyncTargets, ","),
	}
	if msg.Type != "" {
		data["type"] = string(msg.Type)
	}
	if msg.Id != nil {
		data["id"] = msg.Id.String()
	}

	return ns.sendVisible(ctx, "PushMessage", accountIds, data, func(lang string) (string, string) {
		return translateWithArgs(lang, msg.TitleKey, msg.TitleArgs), translateWithArgs(lang, msg.BodyKey, msg.BodyArgs)
	})
}

// filterByPreference drops recipients who switched msg.Type off. Accounts with
// no stored preference get the type's default.
func (ns *NotificationService) filterByPreference(ctx context.Context, msg *interfaces.PushMessage) uuid.UUIDs {
	if msg.Type == "" || ns.preferenceRepo == nil || len(msg.AccountIds) == 0 {
		return msg.AccountIds
	}

	overrides, err := ns.preferenceRepo.GetOverridesForAccounts(ctx, msg.AccountIds, msg.Type)
	if err != nil {
		ns.logger.WarnContext(ctx, "PushMessage: failed to read notification preferences, using defaults",
			zap.String("notification_type", string(msg.Type)),
			zap.Error(err))
		overrides = nil
	}

	return enabledRecipients(msg.AccountIds, msg.Type.DefaultEnabled(), overrides)
}

func enabledRecipients(accountIds uuid.UUIDs, defaultEnabled bool, overrides map[uuid.UUID]bool) uuid.UUIDs {
	result := make(uuid.UUIDs, 0, len(accountIds))
	for _, id := range accountIds {
		enabled, ok := overrides[id]
		if !ok {
			enabled = defaultEnabled
		}
		if enabled {
			result = append(result, id)
		}
	}
	return result
}

// translateWithArgs translates key and, when args are given, formats the
// template with them. Without args the template is returned unchanged so a
// literal "%" in copy never renders as a formatting error.
func translateWithArgs(lang, key string, args []interface{}) string {
	template := localization.Translate(lang, key)
	if len(args) == 0 {
		return template
	}
	return fmt.Sprintf(template, args...)
}
