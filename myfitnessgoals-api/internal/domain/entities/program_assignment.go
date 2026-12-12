package entities

import (
	"myfitnessgoals-api/internal/common/errors"
	"time"

	"github.com/google/uuid"
)

// ProgramAssignmentStatus tracks an assignment through its lifecycle:
//
//	pending_selection ─▶ active ─▶ completed
//	         └────────────────────▶ cancelled
type ProgramAssignmentStatus string

const (
	// ProgramAssignmentPendingSelection: assigned, awaiting a start date.
	ProgramAssignmentPendingSelection ProgramAssignmentStatus = "pending_selection"
	// ProgramAssignmentActive: schedule generated, block in progress.
	ProgramAssignmentActive ProgramAssignmentStatus = "active"
	// ProgramAssignmentCompleted: block end reached.
	ProgramAssignmentCompleted ProgramAssignmentStatus = "completed"
	// ProgramAssignmentCancelled: assignment cancelled.
	ProgramAssignmentCancelled ProgramAssignmentStatus = "cancelled"
)

// ProgramAssignment links a client to their private copy of a program.
// Scheduling details (start date, timezone) are added when the block is
// generated. WeekdayOverrides is the client's standing day-shift: it maps an
// original program-template weekday to the effective weekday they actually
// train it on (e.g. Fri -> Sat), applied uniformly across every week template
// in the program's pattern.
type ProgramAssignment struct {
	Id        uuid.UUID
	ProgramId uuid.UUID // the client's private program copy
	ClientId  uuid.UUID
	TrainerId uuid.UUID
	Status    ProgramAssignmentStatus

	// Scheduling — set when the block is generated (nil/empty until then).
	StartDate        *time.Time
	ClientTimezone   string
	WeekdayOverrides map[time.Weekday]time.Weekday

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// Schedule records the client's start day and timezone and activates the
// assignment. The program's week templates supply the training days — there
// is no separate weekday selection. Only a pending_selection assignment can be
// scheduled; scheduling again is rejected (idempotency guard against
// double-generation).
func (a *ProgramAssignment) Schedule(startDate time.Time, timezone string) error {
	if a.Status != ProgramAssignmentPendingSelection {
		return errors.NewConflictError(errors.ErrProgramAlreadyScheduled, "program_already_scheduled")
	}
	if timezone == "" {
		return errors.NewValidationError(errors.ErrRequiredField, "timezone_required", map[string]interface{}{"field": "timezone"})
	}

	a.StartDate = &startDate
	a.ClientTimezone = timezone
	a.Status = ProgramAssignmentActive
	a.UpdatedAt = time.Now().UTC()
	return nil
}

// MoveTrainingDay shifts one training weekday to a different weekday for the
// rest of the block. fromWeekday is resolved against the *current* effective
// schedule (so moving an already-moved day again works intuitively), and the
// override is stored keyed by the original template weekday so repeated moves
// never compound. toWeekday must not already be an effective training day in
// any week template — a conservative rule that stays safe no matter which
// template is active on a given calendar week.
func (a *ProgramAssignment) MoveTrainingDay(weekTemplates []ProgramWeek, fromWeekday, toWeekday time.Weekday) error {
	if a.Status != ProgramAssignmentActive {
		return errors.NewConflictError(errors.ErrProgramNotActive, "program_not_active")
	}
	if fromWeekday < time.Sunday || fromWeekday > time.Saturday || toWeekday < time.Sunday || toWeekday > time.Saturday {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_weekday", map[string]interface{}{"from_weekday": int(fromWeekday), "to_weekday": int(toWeekday)})
	}
	if fromWeekday == toWeekday {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "weekday_move_target_same_as_source", map[string]interface{}{"weekday": int(fromWeekday)})
	}

	if !trainsOnEffectiveWeekday(weekTemplates, a.WeekdayOverrides, fromWeekday) {
		return errors.NewConflictError(errors.ErrWeekdayNotATrainingDay, "weekday_not_a_training_day")
	}
	if trainsOnEffectiveWeekday(weekTemplates, a.WeekdayOverrides, toWeekday) {
		return errors.NewConflictError(errors.ErrWeekdayAlreadyInUse, "weekday_already_in_use")
	}

	original, ok := originalTemplateWeekday(weekTemplates, a.WeekdayOverrides, fromWeekday)
	if !ok {
		// Unreachable given the trainsOnEffectiveWeekday check above, but fail
		// closed rather than silently no-op.
		return errors.NewConflictError(errors.ErrWeekdayNotATrainingDay, "weekday_not_a_training_day")
	}

	if a.WeekdayOverrides == nil {
		a.WeekdayOverrides = make(map[time.Weekday]time.Weekday)
	}
	if original == toWeekday {
		// Moving back onto the template's own day — the override is now a no-op.
		delete(a.WeekdayOverrides, original)
	} else {
		a.WeekdayOverrides[original] = toWeekday
	}
	a.UpdatedAt = time.Now().UTC()
	return nil
}

// Cancel ends an assignment that is still pending or in progress. A completed
// or already-cancelled assignment can't be cancelled again. The caller removes
// the assignment's still-planned sessions in the same transaction.
func (a *ProgramAssignment) Cancel() error {
	if a.Status != ProgramAssignmentPendingSelection && a.Status != ProgramAssignmentActive {
		return errors.NewConflictError(errors.ErrProgramAssignmentNotCancellable, "program_assignment_not_cancellable")
	}

	a.Status = ProgramAssignmentCancelled
	a.UpdatedAt = time.Now().UTC()
	return nil
}

// effectiveWeekday resolves a template weekday through the override map.
func effectiveWeekday(weekday time.Weekday, overrides map[time.Weekday]time.Weekday) time.Weekday {
	if to, ok := overrides[weekday]; ok {
		return to
	}
	return weekday
}

// trainsOnEffectiveWeekday reports whether some routine day, in some week
// template, currently lands on the given weekday once overrides are applied.
func trainsOnEffectiveWeekday(weekTemplates []ProgramWeek, overrides map[time.Weekday]time.Weekday, weekday time.Weekday) bool {
	for wi := range weekTemplates {
		week := &weekTemplates[wi]
		for di := range week.Days {
			day := &week.Days[di]
			if day.SlotType == ProgramDaySlotRoutine && effectiveWeekday(day.Weekday, overrides) == weekday {
				return true
			}
		}
	}
	return false
}

// originalTemplateWeekday finds the raw template weekday whose effective
// weekday (after overrides) equals target.
func originalTemplateWeekday(weekTemplates []ProgramWeek, overrides map[time.Weekday]time.Weekday, target time.Weekday) (time.Weekday, bool) {
	for wi := range weekTemplates {
		week := &weekTemplates[wi]
		for di := range week.Days {
			day := &week.Days[di]
			if day.SlotType == ProgramDaySlotRoutine && effectiveWeekday(day.Weekday, overrides) == target {
				return day.Weekday, true
			}
		}
	}
	return 0, false
}

func NewProgramAssignment(programId, clientId, trainerId uuid.UUID) (*ProgramAssignment, error) {
	if programId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "program_id_required", map[string]interface{}{"field": "programId"})
	}
	if clientId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "client_id_required", map[string]interface{}{"field": "clientId"})
	}
	if trainerId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "trainer_id_required", map[string]interface{}{"field": "trainerId"})
	}

	now := time.Now().UTC()
	return &ProgramAssignment{
		Id:        uuid.New(),
		ProgramId: programId,
		ClientId:  clientId,
		TrainerId: trainerId,
		Status:    ProgramAssignmentPendingSelection,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
