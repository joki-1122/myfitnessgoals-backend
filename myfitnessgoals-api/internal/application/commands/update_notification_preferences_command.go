package commands

// UpdateNotificationPreferencesCommand sets one or more notification types for
// the current user. Types not listed keep their current value.
type UpdateNotificationPreferencesCommand struct {
	Values map[string]bool
}
