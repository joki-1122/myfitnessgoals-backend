package entities

import (
	"myfitnessgoals-api/internal/common/errors"
	"time"

	"github.com/google/uuid"
)

// ScheduledSessionStatus is the stored state of a calendar session. "missed" is
// NOT stored — it is derived on read (planned + scheduled_date in the past).
type ScheduledSessionStatus string

const (
	ScheduledSessionPlanned ScheduledSessionStatus = "planned"
	ScheduledSessionDone    ScheduledSessionStatus = "done"
)

// ScheduledSession is a dated calendar entry: "do this routine on this date". When
// performed it links the resulting Workout. trainer_id is denormalized so the
// trainer adherence sync path has a covering index. Notes is a snapshot of the
// program day's coaching note at generation time, so a later template edit
// never retroactively rewrites an already-generated session.
type ScheduledSession struct {
	Id                  uuid.UUID
	AssignmentId        uuid.UUID
	ClientId            uuid.UUID
	TrainerId           uuid.UUID
	RoutineId           uuid.UUID
	ScheduledDate       time.Time
	Status              ScheduledSessionStatus
	Notes               *string
	LoadModifierPercent *int
	IsDeload            bool
	CompletedWorkoutId  *uuid.UUID
	OriginalDate        *time.Time
	ReminderSentAt      *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// BuildScheduledSessions generates a block of dated sessions by walking every
// calendar day from startDate across durationWeeks, consulting whichever week
// template is active that calendar week (templates cycle: week n uses
// weekTemplates[n % len(weekTemplates)]), and applying the assignment's
// standing weekday overrides on top.
//
// Resolution per date:
//  1. If the date's weekday is the *original* (from) side of an override, its
//     own slot has been moved away — nothing lands on it.
//  2. Else if the date's weekday is the *effective* (to) side of an override,
//     use the original weekday's row from the active week template instead.
//  3. Else use the date's own weekday row from the active week template.
//
// A resolved "routine" row emits a session; "rest" (or no row at all) emits
// nothing.
//
// All date arithmetic runs in startDate's location (client timezone) using
// civil day increments, so DST transitions never skip or duplicate a day.
func BuildScheduledSessions(
	assignmentId, clientId, trainerId uuid.UUID,
	weekTemplates []ProgramWeek,
	overrides map[time.Weekday]time.Weekday,
	startDate time.Time,
	durationWeeks int,
) ([]*ScheduledSession, error) {

	if len(weekTemplates) == 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "program_requires_at_least_one_week", map[string]interface{}{"field": "weekTemplates"})
	}
	if durationWeeks <= 0 {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "duration_weeks_must_be_positive", map[string]interface{}{"duration_weeks": durationWeeks})
	}

	loc := startDate.Location()
	start := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, loc)
	now := time.Now().UTC()

	totalDays := durationWeeks * 7
	sessions := make([]*ScheduledSession, 0, totalDays)
	for d := 0; d < totalDays; d++ {
		date := start.AddDate(0, 0, d)
		weekIdx := (d / 7) % len(weekTemplates)

		day, ok := resolveEffectiveDay(&weekTemplates[weekIdx], overrides, date.Weekday())
		if !ok || day.SlotType != ProgramDaySlotRoutine {
			continue
		}

		sessions = append(sessions, &ScheduledSession{
			Id:                  uuid.New(),
			AssignmentId:        assignmentId,
			ClientId:            clientId,
			TrainerId:           trainerId,
			RoutineId:           *day.RoutineId,
			ScheduledDate:       date,
			Status:              ScheduledSessionPlanned,
			Notes:               day.Notes,
			LoadModifierPercent: weekTemplates[weekIdx].LoadModifierPercent,
			IsDeload:            weekTemplates[weekIdx].IsDeload,
			CreatedAt:           now,
			UpdatedAt:           now,
		})
	}

	return sessions, nil
}

// resolveEffectiveDay finds the ProgramDay row (if any) that lands on weekday
// once the assignment's overrides are applied, per BuildScheduledSessions'
// three-step resolution rule.
func resolveEffectiveDay(week *ProgramWeek, overrides map[time.Weekday]time.Weekday, weekday time.Weekday) (ProgramDay, bool) {
	if _, movedAway := overrides[weekday]; movedAway {
		return ProgramDay{}, false
	}

	sourceWeekday := weekday
	for original, effective := range overrides {
		if effective == weekday {
			sourceWeekday = original
			break
		}
	}

	for i := range week.Days {
		if week.Days[i].Weekday == sourceWeekday {
			return week.Days[i], true
		}
	}
	return ProgramDay{}, false
}

// IsMissed derives the (non-stored) missed state: a planned session whose date is
// before "today" in the given location. ScheduledDate is a calendar date (a
// Postgres DATE read back as UTC midnight), so its year/month/day are taken as
// they are rather than converted into loc, which would shift it to the
// previous day for timezones behind UTC.
func (s *ScheduledSession) IsMissed(now time.Time, loc *time.Location) bool {
	if s.Status != ScheduledSessionPlanned {
		return false
	}
	localNow := now.In(loc)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)
	scheduled := time.Date(s.ScheduledDate.Year(), s.ScheduledDate.Month(), s.ScheduledDate.Day(), 0, 0, 0, 0, time.UTC)
	return scheduled.Before(today)
}

// Reschedule moves a still-planned session to a new date. OriginalDate is set
// only on the first reschedule, so it always preserves the true original date
// across repeated moves. ReminderSentAt is cleared so the reminder cron
// reconsiders the session against its new date instead of treating it as
// already notified. Callers must check for a date collision against sibling
// sessions in the same assignment before calling this (that check needs a
// repository query, so it isn't done here).
func (s *ScheduledSession) Reschedule(newDate time.Time) error {
	if s.Status != ScheduledSessionPlanned {
		return errors.NewConflictError(errors.ErrSessionNotReschedulable, "only_planned_sessions_can_be_rescheduled")
	}

	if s.OriginalDate == nil {
		original := s.ScheduledDate
		s.OriginalDate = &original
	}
	s.ScheduledDate = newDate
	s.ReminderSentAt = nil
	s.UpdatedAt = time.Now().UTC()
	return nil
}

// Complete marks a session done and links the workout that fulfilled it. A
// session may be completed regardless of whether its scheduled_date is in the
// past — that's the catch-up behavior: a missed session remains completable.
func (s *ScheduledSession) Complete(workoutId uuid.UUID) error {
	if s.Status == ScheduledSessionDone {
		return errors.NewConflictError(errors.ErrSessionAlreadyCompleted, "session_already_completed")
	}
	if workoutId == uuid.Nil {
		return errors.NewValidationError(errors.ErrRequiredField, "workout_id_required", map[string]interface{}{"field": "workoutId"})
	}

	s.Status = ScheduledSessionDone
	s.CompletedWorkoutId = &workoutId
	s.UpdatedAt = time.Now().UTC()
	return nil
}
