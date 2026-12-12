package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/entities"
)

// AdminActivityFilter narrows the admin activity list. All fields are optional;
// a nil pointer / empty string means "no constraint on this attribute". From is
// inclusive and To is exclusive, matching the half-open range the request layer
// validates (From < To).
type AdminActivityFilter struct {
	ActorId      *uuid.UUID // initiator
	SubjectId    *uuid.UUID // affected party
	Action       string     // created | updated | deleted
	ResourceType string     // workout | routine | exercise
	From         *time.Time
	To           *time.Time
}

// AdminActivityRow is a denormalized activity entry for the admin view. It
// carries the raw activity columns plus the resolved display name, email and
// profile photo of both the initiator (actor) and the affected party (subject),
// joined from the trainers/clients profile tables, accounts and account_assets.
// Name/email are empty strings and PhotoUrl is nil when the referenced account
// has since been hard-deleted or has no profile image.
type AdminActivityRow struct {
	Id              uuid.UUID
	SubjectId       uuid.UUID
	SubjectName     string
	SubjectEmail    string
	SubjectPhotoUrl *string
	ActorId         uuid.UUID
	ActorType       string
	ActorName       string
	ActorEmail      string
	ActorPhotoUrl   *string
	Action          string
	ResourceType    string
	ResourceId      uuid.UUID
	Summary         string
	CreatedAt       time.Time
}

type ActivityLogRepository interface {
	// Create persists a single activity entry. Activity recording is best-effort
	// at the call site, but the repository still surfaces errors for logging.
	Create(ctx context.Context, log *entities.ActivityLog) error

	// ListByClient returns one keyset-paginated page of a client's activity,
	// newest first ((created_at, id) DESC). cursorCreatedAt/cursorId are the
	// anchor from the previous page (both nil for the first page); rows strictly
	// older than the anchor are returned. Pass limit+1 to detect a further page.
	ListByClient(
		ctx context.Context,
		subjectUserId uuid.UUID,
		cursorCreatedAt *time.Time,
		cursorId *uuid.UUID,
		limit int,
	) ([]entities.ActivityLog, error)

	// ListForAdmin returns one offset-paginated page of activity across all
	// users, newest first ((created_at, id) DESC), with initiator/affected names
	// resolved. The filter is applied as a conjunction of its set fields. It also
	// returns the total matching count (ignoring page/pageSize) for pagination.
	ListForAdmin(
		ctx context.Context,
		filter AdminActivityFilter,
		page, pageSize int,
	) ([]AdminActivityRow, int64, error)
}
