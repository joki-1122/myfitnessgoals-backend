package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

// AdminClientRow is a denormalized client row returned by GetPaginatedAdmin.
// It carries the client fields the admin UI needs, the email (from accounts),
// and the most recent active assigned trainer (nil when the client has no
// active contracts). ActiveContractsTotal is the total active contracts for
// the client — the service derives the "+N more" indicator from this.
type AdminClientRow struct {
	Id                   uuid.UUID
	FirstName            string
	LastName             string
	Email                string
	Sex                  string
	DateOfBirth          time.Time
	CreatedAt            time.Time
	AssignedTrainerId    *uuid.UUID
	AssignedTrainerName  *string
	ActiveContractsTotal int
	// LastActiveAt is when the client account was last active. Always set
	// (last_active_at is NOT NULL, seeded at registration).
	LastActiveAt time.Time
	// ProfilePictureUrl is the client's profile image URL, or nil when the
	// client has no profile image asset.
	ProfilePictureUrl *string
}

// AdminDailySignup is one bucket in the daily acquisition series. Day is the
// UTC date floor; Count is how many clients had a created_at within that day.
type AdminDailySignup struct {
	Day   time.Time
	Count int
}

// AdminClientStats is the rollup the admin stats endpoint returns. The daily
// series is always gap-filled to exactly `days` entries (oldest → newest).
type AdminClientStats struct {
	TotalClients  int64
	NewLast7Days  int
	NewLast30Days int
	DailySignups  []AdminDailySignup
}

type ClientRepository interface {
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.Client, error)
	Create(ctx context.Context, client *entities.Client) error
	GetClientById(ctx context.Context, id uuid.UUID) (*entities.Client, error)
	GetClientByEmail(ctx context.Context, email string) (*entities.Client, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Update(ctx context.Context, client *entities.Client) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)

	// Admin-only browse endpoints. sort selects the ordering: "last_active" orders by
	// last_active_at ascending (most dormant first, to surface inactive accounts),
	// "last_active_desc" by last_active_at descending (most recently active first); any
	// other value falls back to created_at descending.
	GetPaginatedAdmin(ctx context.Context, page, pageSize int, search string, trainerId *uuid.UUID, unassignedOnly bool, sort string) ([]AdminClientRow, int64, error)
	GetClientStats(ctx context.Context, days int) (AdminClientStats, error)
}
