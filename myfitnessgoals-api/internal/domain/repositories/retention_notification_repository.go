package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ClientTrainerRow is a trainer with an active contract with a client, plus the
// client's name for notification copy.
type ClientTrainerRow struct {
	TrainerId       uuid.UUID
	ClientFirstName string
	ClientLastName  string
}

// MissedSessionRow is a scheduled session whose day has passed (in the
// client's timezone) without being done, for a pair that still has an active
// contract.
type MissedSessionRow struct {
	SessionId       uuid.UUID
	ClientId        uuid.UUID
	TrainerId       uuid.UUID
	ClientFirstName string
	ClientLastName  string
	ScheduledDate   time.Time
}

// EndingContractRow is an active contract ending soon with no pending renewal.
type EndingContractRow struct {
	ContractId       uuid.UUID
	ClientId         uuid.UUID
	TrainerId        uuid.UUID
	EndDate          time.Time
	ClientFirstName  string
	ClientLastName   string
	TrainerFirstName string
	TrainerLastName  string
}

// RetentionNotificationRepository holds the read queries behind the retention
// notifications (#357, #359).
type RetentionNotificationRepository interface {
	// ListActiveTrainersForClient returns every trainer with an active contract
	// with the client.
	ListActiveTrainersForClient(ctx context.Context, clientId uuid.UUID) ([]ClientTrainerRow, error)
	// ListRecentlyMissedSessions returns planned sessions dated before "today"
	// in each assignment's client timezone and no more than lookbackDays
	// before it. The lookback bounds the scan and stops a first run from
	// alerting about long-past sessions.
	ListRecentlyMissedSessions(ctx context.Context, now time.Time, lookbackDays int) ([]MissedSessionRow, error)
	// ListContractsEndingBetween returns active contracts whose end date is in
	// [from, to) and that have no pending renewal request.
	ListContractsEndingBetween(ctx context.Context, from, to time.Time) ([]EndingContractRow, error)
}
