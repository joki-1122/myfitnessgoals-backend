package requests

// TestSubscriptionReminderRequest targets a single account for a manual
// subscription-reminder test push. Exactly one of AccountID or Email must be set.
type TestSubscriptionReminderRequest struct {
	AccountID string `json:"account_id"`
	Email     string `json:"email"`
}
