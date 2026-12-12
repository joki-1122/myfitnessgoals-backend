package valueobjects

// NotificationType identifies a user-configurable kind of visible push. Each
// type can be switched off per account; the stored row is an override of the
// type's default, so an account with no row gets DefaultEnabled().
type NotificationType string

const (
	// Trainer: a client logged a workout.
	NotificationClientWorkoutCompleted NotificationType = "client_workout_completed"
	// Trainer: a client's scheduled program session passed without being done.
	NotificationClientMissedSession NotificationType = "client_missed_session"
	// Trainer: opt-in morning summary of clients inactive for 5+ days.
	NotificationInactiveClientsSummary NotificationType = "inactive_clients_summary"
	// Client: the coach assigned or changed their plan.
	NotificationPlanUpdated NotificationType = "plan_updated"
	// Trainer + client: a coaching contract is about to end.
	NotificationContractEnding NotificationType = "contract_ending"
)

var trainerNotificationTypes = []NotificationType{
	NotificationClientWorkoutCompleted,
	NotificationClientMissedSession,
	NotificationInactiveClientsSummary,
	NotificationContractEnding,
}

var clientNotificationTypes = []NotificationType{
	NotificationPlanUpdated,
	NotificationContractEnding,
}

// NotificationTypesFor returns the configurable types that apply to an account
// type ("trainer" / "client"), in display order. Unknown account types get none.
func NotificationTypesFor(accountType string) []NotificationType {
	switch accountType {
	case "trainer":
		return append([]NotificationType(nil), trainerNotificationTypes...)
	case "client":
		return append([]NotificationType(nil), clientNotificationTypes...)
	default:
		return nil
	}
}

// AppliesTo reports whether the type is configurable for the account type.
func (t NotificationType) AppliesTo(accountType string) bool {
	for _, candidate := range NotificationTypesFor(accountType) {
		if candidate == t {
			return true
		}
	}
	return false
}

// DefaultEnabled is the value used when the account has not set the type.
// Summaries are opt-in; event notifications are on by default.
func (t NotificationType) DefaultEnabled() bool {
	return t != NotificationInactiveClientsSummary
}
