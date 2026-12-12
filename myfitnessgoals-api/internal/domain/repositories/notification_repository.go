package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

// NotificationPreferenceRepository stores per-account overrides of a
// notification type's default. A missing row means "use the default".
type NotificationPreferenceRepository interface {
	// GetOverrides returns the stored overrides for one account, keyed by type.
	GetOverrides(ctx context.Context, accountId uuid.UUID) (map[valueobjects.NotificationType]bool, error)
	// GetOverridesForAccounts returns the stored value of one type for each of
	// the given accounts that has an override.
	GetOverridesForAccounts(ctx context.Context, accountIds uuid.UUIDs, notificationType valueobjects.NotificationType) (map[uuid.UUID]bool, error)
	// Upsert stores the given values for one account.
	Upsert(ctx context.Context, accountId uuid.UUID, values map[valueobjects.NotificationType]bool) error
	// ListAccountsWithEnabled returns accounts that explicitly enabled the type.
	// Used for opt-in types whose default is off.
	ListAccountsWithEnabled(ctx context.Context, notificationType valueobjects.NotificationType) (uuid.UUIDs, error)
}

// NotificationDeliveryRepository records which one-off notifications were
// already sent, so scheduled jobs never notify twice for the same thing.
type NotificationDeliveryRepository interface {
	// Claim records (account, type, dedupeKey) and reports whether this call
	// created the record. false means it was already sent and must be skipped.
	Claim(ctx context.Context, accountId uuid.UUID, notificationType valueobjects.NotificationType, dedupeKey string, sentAt time.Time) (bool, error)
	// Release removes a claim whose push failed, so the next run retries it.
	Release(ctx context.Context, accountId uuid.UUID, notificationType valueobjects.NotificationType, dedupeKey string) error
	// DeleteSentBefore removes claims older than the given time and returns how
	// many were deleted. Claims only matter inside each job's lookback window.
	DeleteSentBefore(ctx context.Context, before time.Time) (int64, error)
}

// PlanChangeVariant says whether the coach handed over a new plan or edited one.
type PlanChangeVariant string

const (
	PlanChangeAssigned PlanChangeVariant = "assigned"
	PlanChangeUpdated  PlanChangeVariant = "updated"
)

// PlanSubjectType is the kind of resource a plan change points at.
type PlanSubjectType string

const (
	PlanSubjectProgram PlanSubjectType = "program"
	PlanSubjectRoutine PlanSubjectType = "routine"
)

// PendingPlanNotification is one client's not-yet-sent "your coach updated your
// plan" push. There is at most one per client; each new change pushes DueAt
// back (debounce), capped at FirstQueuedAt + max wait.
type PendingPlanNotification struct {
	ClientId      uuid.UUID
	TrainerId     uuid.UUID
	Variant       PlanChangeVariant
	SubjectType   PlanSubjectType
	SubjectId     uuid.UUID
	FirstQueuedAt time.Time
	DueAt         time.Time
}

// PlanNotificationQueueRepository holds debounced plan-change pushes.
type PlanNotificationQueueRepository interface {
	// Enqueue inserts or merges the client's pending notification. An existing
	// "assigned" entry stays "assigned" (and keeps its subject); DueAt becomes
	// min(change.DueAt, existing.FirstQueuedAt + maxWait).
	Enqueue(ctx context.Context, change *PendingPlanNotification, maxWait time.Duration) error
	// TakeDue atomically removes and returns every entry due at or before now.
	TakeDue(ctx context.Context, now time.Time) ([]PendingPlanNotification, error)
	// Requeue puts back an entry whose push failed, due at dueAt. A newer
	// change queued for the client meanwhile wins (it is sent anyway).
	Requeue(ctx context.Context, pending *PendingPlanNotification, dueAt time.Time) error
}
