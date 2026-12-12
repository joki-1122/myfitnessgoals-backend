package dtos

// NotificationPreferenceDto is one configurable notification type and whether
// it is on for the current user.
type NotificationPreferenceDto struct {
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}
