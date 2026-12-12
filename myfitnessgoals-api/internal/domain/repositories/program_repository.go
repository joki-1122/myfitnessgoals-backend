package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

// ProgramSummary is the little a list of assignments needs to show about each
// assignment's program.
type ProgramSummary struct {
	Title         string
	DurationWeeks int
}

type ProgramRepository interface {
	Create(ctx context.Context, program *entities.Program) error
	Get(ctx context.Context, id uuid.UUID) (*entities.Program, error)
	Update(ctx context.Context, program *entities.Program) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetPaginated(ctx context.Context, userId uuid.UUID, userType string, page, pageSize int, search string) ([]entities.Program, int64, error)
	// AssignCopy atomically persists a client's private program copy: the copied
	// routines, the copied program (with membership), and the assignment record.
	AssignCopy(ctx context.Context, programCopy *entities.Program, routineCopies []*entities.Routine, assignment *entities.ProgramAssignment) error
	GetAssignment(ctx context.Context, id uuid.UUID) (*entities.ProgramAssignment, error)
	// ListClientAssignments pages a client's assignments, newest first. A
	// non-nil trainerId limits the list to assignments from that trainer.
	ListClientAssignments(ctx context.Context, clientId uuid.UUID, trainerId *uuid.UUID, page, pageSize int) ([]entities.ProgramAssignment, int64, error)
	// CancelAssignment atomically marks the assignment cancelled (only from
	// pending_selection or active) and soft-deletes its still-planned sessions.
	// Done sessions are kept as history. Returns the number of sessions removed.
	CancelAssignment(ctx context.Context, assignment *entities.ProgramAssignment) (int, error)
	// GetProgramSummaries batches the title/duration lookup for a page of
	// assignments, keyed by program id. Soft-deleted programs are included so
	// history still shows a title.
	GetProgramSummaries(ctx context.Context, programIds []uuid.UUID) (map[uuid.UUID]ProgramSummary, error)
	// ListAssignmentSessions returns one assignment's non-deleted sessions,
	// ordered by date: a single client's calendar without a full sync.
	ListAssignmentSessions(ctx context.Context, assignmentId uuid.UUID) ([]entities.ScheduledSession, error)
	// HasActiveAssignmentForProgram reports whether a program (a client's
	// copy) backs an active assignment, i.e. already has generated sessions.
	HasActiveAssignmentForProgram(ctx context.Context, programId uuid.UUID) (bool, error)
	// HasOpenAssignmentForProgram reports whether a program (a client's copy)
	// backs an assignment that is still running or waiting for its start date.
	HasOpenAssignmentForProgram(ctx context.Context, programId uuid.UUID) (bool, error)
	// CompleteFinishedAssignments marks every active assignment completed once
	// it has no session left dated today or later in its client's timezone.
	// Returns the assignments it completed (id, client, trainer set).
	CompleteFinishedAssignments(ctx context.Context, now time.Time) ([]entities.ProgramAssignment, error)
	// ScheduleBlock atomically activates the assignment (only from pending_selection)
	// and inserts the generated session block.
	ScheduleBlock(ctx context.Context, assignment *entities.ProgramAssignment, sessions []*entities.ScheduledSession) error
	GetScheduledSession(ctx context.Context, id uuid.UUID) (*entities.ScheduledSession, error)
	UpdateScheduledSession(ctx context.Context, session *entities.ScheduledSession) error
	// HasPlannedSessionOnDate reports whether another planned session in the same
	// assignment already occupies the given date, excluding excludeSessionId.
	HasPlannedSessionOnDate(ctx context.Context, assignmentId uuid.UUID, date time.Time, excludeSessionId uuid.UUID) (bool, error)
	// MoveScheduledWeekday atomically persists the assignment's updated
	// WeekdayOverrides and shifts every still-planned session on fromWeekday
	// (on or after notBefore) to toWeekday. A session whose new date would fall
	// before notBefore stays where it is, so a move never creates a session that
	// is already missed. Returns the number of sessions shifted.
	MoveScheduledWeekday(ctx context.Context, assignment *entities.ProgramAssignment, fromWeekday, toWeekday time.Weekday, notBefore time.Time) (int, error)
	// UpsertTrainingMaxes replaces the load for each (routine, exercise) pair
	// on the assignment, inserting new rows or updating existing ones. It also
	// bumps the assignment's updated_at: training maxes travel inside the
	// assignment sync payload, so without the bump mobile never re-fetches them.
	UpsertTrainingMaxes(ctx context.Context, assignmentId uuid.UUID, maxes []entities.TrainingMax) error
	GetTrainingMaxes(ctx context.Context, assignmentId uuid.UUID) ([]entities.TrainingMax, error)
	// GetTrainingMaxesForAssignments batches the lookup for a page of
	// assignments (e.g. the sync endpoint) to avoid one query per assignment.
	GetTrainingMaxesForAssignments(ctx context.Context, assignmentIds []uuid.UUID) (map[uuid.UUID][]entities.TrainingMax, error)
	// ListSessionsNeedingReminder finds planned, not-yet-reminded sessions
	// scheduled for "tomorrow" in each session's assignment's client timezone.
	ListSessionsNeedingReminder(ctx context.Context, now time.Time) ([]entities.ScheduledSession, error)
	// MarkSessionsReminded stamps reminder_sent_at so a later run never double-notifies.
	MarkSessionsReminded(ctx context.Context, sessionIds []uuid.UUID, sentAt time.Time) error
	// Keyset-paginated sync (composite updated_at,id cursor) for the per-client /
	// per-trainer calendar tables.
	SyncAssignments(ctx context.Context, updatedAt time.Time, lastId *uuid.UUID, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.ProgramAssignment, error)
	SyncScheduledSessions(ctx context.Context, updatedAt time.Time, lastId *uuid.UUID, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.ScheduledSession, error)
}
