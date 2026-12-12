package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

// EmailConfirmationRepository holds the queries behind the email confirmation
// jobs (#355). Implemented by the account repository.
type EmailConfirmationRepository interface {
	// ListUnconfirmedForReminder returns unconfirmed accounts created in
	// [createdAfter, createdBefore) that have received exactly remindersSent
	// reminders and got no confirmation email since sentBefore.
	ListUnconfirmedForReminder(ctx context.Context, createdAfter, createdBefore, sentBefore time.Time, remindersSent, limit int) ([]entities.Account, error)
	// MarkConfirmationReminderSent records that reminder number `reminder` went out.
	MarkConfirmationReminderSent(ctx context.Context, account *entities.Account, reminder int, sentAt time.Time) error
	// ListAbandonedUnconfirmed returns unconfirmed accounts created before
	// createdBefore with no activity since inactiveSince.
	ListAbandonedUnconfirmed(ctx context.Context, createdBefore, inactiveSince time.Time, limit int) ([]entities.Account, error)
}
