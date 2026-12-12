package requests

import "myfitnessgoals-api/internal/application/commands"

type NotificationPreferenceItem struct {
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// UpdateNotificationPreferencesRequest is the PATCH body: only the listed
// types change.
type UpdateNotificationPreferencesRequest struct {
	Preferences []NotificationPreferenceItem `json:"preferences"`
}

func (r *UpdateNotificationPreferencesRequest) ToCommand() *commands.UpdateNotificationPreferencesCommand {
	values := make(map[string]bool, len(r.Preferences))
	for _, item := range r.Preferences {
		values[item.Type] = item.Enabled
	}
	return &commands.UpdateNotificationPreferencesCommand{Values: values}
}
