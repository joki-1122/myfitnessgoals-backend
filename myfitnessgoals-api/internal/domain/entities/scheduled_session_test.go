package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func routineDay(weekday time.Weekday, routineId uuid.UUID) ProgramDay {
	return ProgramDay{Weekday: weekday, SlotType: ProgramDaySlotRoutine, RoutineId: &routineId}
}

func restDay(weekday time.Weekday) ProgramDay {
	return ProgramDay{Weekday: weekday, SlotType: ProgramDaySlotRest}
}

func TestBuildScheduledSessions_SingleWeekTemplateRepeats(t *testing.T) {
	a, c, tr := uuid.New(), uuid.New(), uuid.New()
	rMon, rThu := uuid.New(), uuid.New()

	// Mon 2026-06-01. One week template: Mon->A, Thu->B, rest otherwise. 2 weeks.
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	weeks := []ProgramWeek{{Days: []ProgramDay{routineDay(time.Monday, rMon), routineDay(time.Thursday, rThu)}}}

	sessions, err := BuildScheduledSessions(a, c, tr, weeks, nil, start, 2)
	require.NoError(t, err)
	require.Len(t, sessions, 4)

	wantRoutine := []uuid.UUID{rMon, rThu, rMon, rThu}
	wantDates := []time.Time{
		time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),  // Mon
		time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC),  // Thu
		time.Date(2026, 6, 8, 0, 0, 0, 0, time.UTC),  // Mon
		time.Date(2026, 6, 11, 0, 0, 0, 0, time.UTC), // Thu
	}
	for i, s := range sessions {
		assert.Equal(t, wantRoutine[i], s.RoutineId, "routine at %d", i)
		assert.Equal(t, wantDates[i], s.ScheduledDate, "date at %d", i)
		assert.Equal(t, ScheduledSessionPlanned, s.Status)
		assert.Equal(t, c, s.ClientId)
		assert.Equal(t, tr, s.TrainerId)
	}
}

func TestBuildScheduledSessions_RestDaysProduceNothing(t *testing.T) {
	rMon := uuid.New()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) // Monday

	// Tuesday has an explicit rest row (carrying a note); every other
	// non-Monday weekday has no row at all (implicit rest) — both must be
	// silently skipped.
	note := "Active recovery"
	weeks := []ProgramWeek{{Days: []ProgramDay{
		routineDay(time.Monday, rMon),
		{Weekday: time.Tuesday, SlotType: ProgramDaySlotRest, Notes: &note},
	}}}

	sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, 1)
	require.NoError(t, err)
	require.Len(t, sessions, 1, "only Monday should produce a session")
	assert.Equal(t, rMon, sessions[0].RoutineId)
}

func TestBuildScheduledSessions_CyclingWeekTemplates(t *testing.T) {
	rA, rB := uuid.New(), uuid.New()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) // Monday

	// Week 0: Monday -> A. Week 1: Monday -> B. Alternating over 4 weeks.
	weeks := []ProgramWeek{
		{Days: []ProgramDay{routineDay(time.Monday, rA)}},
		{Days: []ProgramDay{routineDay(time.Monday, rB)}},
	}

	sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, 4)
	require.NoError(t, err)
	require.Len(t, sessions, 4)
	assert.Equal(t, []uuid.UUID{rA, rB, rA, rB}, []uuid.UUID{
		sessions[0].RoutineId, sessions[1].RoutineId, sessions[2].RoutineId, sessions[3].RoutineId,
	}, "week templates must cycle: week n uses weekTemplates[n % len(weekTemplates)]")
}

func TestBuildScheduledSessions_SnapshotsLoadModifierAndDeload(t *testing.T) {
	rMon := uuid.New()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) // Monday

	modifier := -25
	weeks := []ProgramWeek{
		{Days: []ProgramDay{routineDay(time.Monday, rMon)}, LoadModifierPercent: &modifier, IsDeload: true},
		{Days: []ProgramDay{routineDay(time.Monday, rMon)}}, // unset: nil/false
	}

	sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, 2)
	require.NoError(t, err)
	require.Len(t, sessions, 2)

	require.NotNil(t, sessions[0].LoadModifierPercent)
	assert.Equal(t, -25, *sessions[0].LoadModifierPercent)
	assert.True(t, sessions[0].IsDeload)

	assert.Nil(t, sessions[1].LoadModifierPercent, "an unset modifier must snapshot as nil, not be coerced to 0")
	assert.False(t, sessions[1].IsDeload)
}

func TestBuildScheduledSessions_WeekdayOverrides(t *testing.T) {
	rMon, rWed := uuid.New(), uuid.New()
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) // Monday

	t.Run("moved-away weekday produces nothing, target weekday gets the original slot", func(t *testing.T) {
		weeks := []ProgramWeek{{Days: []ProgramDay{routineDay(time.Friday, rMon)}}}
		overrides := map[time.Weekday]time.Weekday{time.Friday: time.Saturday}

		sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, overrides, start, 1)
		require.NoError(t, err)
		require.Len(t, sessions, 1)
		assert.Equal(t, time.Saturday, sessions[0].ScheduledDate.Weekday())
		assert.Equal(t, rMon, sessions[0].RoutineId)
	})

	t.Run("override is a no-op for a week whose original day is rest that week", func(t *testing.T) {
		// Week 0's Friday trains; week 1's Friday is rest. The override
		// (Friday -> Saturday) applies uniformly, so week 1 must produce
		// nothing on Saturday either.
		weeks := []ProgramWeek{
			{Days: []ProgramDay{routineDay(time.Friday, rMon)}},
			{Days: []ProgramDay{routineDay(time.Wednesday, rWed)}}, // Friday implicitly rest this week
		}
		overrides := map[time.Weekday]time.Weekday{time.Friday: time.Saturday}

		sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, overrides, start, 2)
		require.NoError(t, err)
		// Week 0: Friday moved -> Saturday session. Week 1: Wednesday session, no Saturday session.
		require.Len(t, sessions, 2)
		assert.Equal(t, time.Saturday, sessions[0].ScheduledDate.Weekday())
		assert.Equal(t, rMon, sessions[0].RoutineId)
		assert.Equal(t, time.Wednesday, sessions[1].ScheduledDate.Weekday())
		assert.Equal(t, rWed, sessions[1].RoutineId)
	})
}

func TestBuildScheduledSessions_Validation(t *testing.T) {
	start := time.Now()
	weeks := []ProgramWeek{{Days: []ProgramDay{routineDay(time.Monday, uuid.New())}}}

	_, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), nil, nil, start, 1)
	assert.Error(t, err, "empty week templates")
	_, err = BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, 0)
	assert.Error(t, err, "zero duration")
	_, err = BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, -1)
	assert.Error(t, err, "negative duration")
}

// Spring-forward DST must not skip or duplicate a civil day.
func TestBuildScheduledSessions_DSTNoSkip(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)

	// US DST spring-forward 2026: Sun Mar 8. Start Mon Mar 2, train every day, 2 weeks.
	start := time.Date(2026, 3, 2, 0, 0, 0, 0, loc)
	days := make([]ProgramDay, 0, 7)
	for w := time.Sunday; w <= time.Saturday; w++ {
		days = append(days, routineDay(w, uuid.New()))
	}
	weeks := []ProgramWeek{{Days: days}}

	sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, 2)
	require.NoError(t, err)
	require.Len(t, sessions, 14)

	for i := 1; i < len(sessions); i++ {
		diff := sessions[i].ScheduledDate.Sub(sessions[i-1].ScheduledDate)
		// Consecutive civil days across the DST boundary are 23h or 25h apart, never 0 or 48h.
		assert.Greater(t, diff.Hours(), 20.0, "no duplicate/zero-gap day at %d", i)
		assert.Less(t, diff.Hours(), 28.0, "no skipped day at %d", i)
	}
}

func TestScheduledSession_IsMissed(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 6, 10, 12, 0, 0, 0, loc)

	past := &ScheduledSession{Status: ScheduledSessionPlanned, ScheduledDate: time.Date(2026, 6, 5, 0, 0, 0, 0, loc)}
	assert.True(t, past.IsMissed(now, loc), "past planned = missed")

	future := &ScheduledSession{Status: ScheduledSessionPlanned, ScheduledDate: time.Date(2026, 6, 20, 0, 0, 0, 0, loc)}
	assert.False(t, future.IsMissed(now, loc), "future planned = not missed")

	doneLate := &ScheduledSession{Status: ScheduledSessionDone, ScheduledDate: time.Date(2026, 6, 5, 0, 0, 0, 0, loc)}
	assert.False(t, doneLate.IsMissed(now, loc), "done is never missed")
}

func FuzzBuildScheduledSessions(f *testing.F) {
	f.Add(int64(1780000000), 4, uint8(0b0010010)) // Mon+Thu, 4 weeks
	f.Add(int64(1735689600), 1, uint8(0b1111111))

	f.Fuzz(func(t *testing.T, startUnix int64, durationWeeks int, mask uint8) {
		// Clamp to sane ranges so the generator's contract preconditions hold.
		startUnix = 1577836800 + (startUnix%315360000+315360000)%315360000 // 2020..2030
		durationWeeks = durationWeeks%12 + 1                               // 1..12

		var days []ProgramDay
		weekdayRoutine := make(map[time.Weekday]uuid.UUID)
		for w := time.Sunday; w <= time.Saturday; w++ {
			if mask&(1<<uint(w)) != 0 {
				routineId := uuid.New()
				weekdayRoutine[w] = routineId
				days = append(days, routineDay(w, routineId))
			}
		}
		if len(days) == 0 {
			return // generator requires at least one training day
		}
		weeks := []ProgramWeek{{Days: days}}
		start := time.Unix(startUnix, 0).UTC()

		sessions, err := BuildScheduledSessions(uuid.New(), uuid.New(), uuid.New(), weeks, nil, start, durationWeeks)
		require.NoError(t, err)

		// Invariant 1: exactly durationWeeks * numTrainingDays sessions.
		assert.Len(t, sessions, durationWeeks*len(days))

		for i, s := range sessions {
			// Invariant 2: every session falls on a training weekday.
			wantRoutine, ok := weekdayRoutine[s.ScheduledDate.Weekday()]
			assert.True(t, ok)
			// Invariant 3: the session's routine matches that weekday's slot.
			assert.Equal(t, wantRoutine, s.RoutineId)
			// Invariant 4: strictly increasing dates.
			if i > 0 {
				assert.True(t, s.ScheduledDate.After(sessions[i-1].ScheduledDate))
			}
		}
	})
}

func newTestSession(status ScheduledSessionStatus) *ScheduledSession {
	return &ScheduledSession{
		Id:            uuid.New(),
		AssignmentId:  uuid.New(),
		ClientId:      uuid.New(),
		TrainerId:     uuid.New(),
		RoutineId:     uuid.New(),
		ScheduledDate: time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC),
		Status:        status,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
}

func TestScheduledSession_Reschedule(t *testing.T) {
	newDate := time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)

	t.Run("moves a planned session and sets original date on first reschedule", func(t *testing.T) {
		s := newTestSession(ScheduledSessionPlanned)
		originalDate := s.ScheduledDate

		err := s.Reschedule(newDate)
		require.NoError(t, err)
		assert.Equal(t, newDate, s.ScheduledDate)
		require.NotNil(t, s.OriginalDate)
		assert.Equal(t, originalDate, *s.OriginalDate)
	})

	t.Run("clears a stale reminder so the cron reconsiders the new date", func(t *testing.T) {
		s := newTestSession(ScheduledSessionPlanned)
		sentAt := time.Now().UTC()
		s.ReminderSentAt = &sentAt

		require.NoError(t, s.Reschedule(newDate))
		assert.Nil(t, s.ReminderSentAt, "a reminder already sent for the old date must not suppress a reminder for the new one")
	})

	t.Run("a second reschedule keeps the true original date", func(t *testing.T) {
		s := newTestSession(ScheduledSessionPlanned)
		originalDate := s.ScheduledDate

		require.NoError(t, s.Reschedule(newDate))
		secondDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
		require.NoError(t, s.Reschedule(secondDate))

		assert.Equal(t, secondDate, s.ScheduledDate)
		require.NotNil(t, s.OriginalDate)
		assert.Equal(t, originalDate, *s.OriginalDate, "original date must not be overwritten by later reschedules")
	})

	t.Run("rejects rescheduling a done session", func(t *testing.T) {
		s := newTestSession(ScheduledSessionDone)
		err := s.Reschedule(newDate)
		assert.Error(t, err)
	})
}

func TestScheduledSession_Complete(t *testing.T) {
	t.Run("marks a planned session done and links the workout", func(t *testing.T) {
		s := newTestSession(ScheduledSessionPlanned)
		workoutId := uuid.New()

		err := s.Complete(workoutId)
		require.NoError(t, err)
		assert.Equal(t, ScheduledSessionDone, s.Status)
		require.NotNil(t, s.CompletedWorkoutId)
		assert.Equal(t, workoutId, *s.CompletedWorkoutId)
	})

	t.Run("catch-up: completes a session whose scheduled date is in the past", func(t *testing.T) {
		s := newTestSession(ScheduledSessionPlanned)
		s.ScheduledDate = time.Now().UTC().AddDate(0, 0, -30) // 30 days overdue

		err := s.Complete(uuid.New())
		assert.NoError(t, err, "a missed (overdue) session must remain completable")
	})

	t.Run("rejects completing an already-done session", func(t *testing.T) {
		s := newTestSession(ScheduledSessionDone)
		err := s.Complete(uuid.New())
		assert.Error(t, err)
	})

	t.Run("rejects a nil workout id", func(t *testing.T) {
		s := newTestSession(ScheduledSessionPlanned)
		err := s.Complete(uuid.Nil)
		assert.Error(t, err)
	})
}

// A DATE column comes back as UTC midnight. Converting it into a timezone
// behind UTC would turn today's session into yesterday's and flag it missed
// on the day itself.
func TestScheduledSession_IsMissed_TimezoneBehindUTC(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)

	// 09:00 on 2026-11-20 in New York.
	now := time.Date(2026, 11, 20, 14, 0, 0, 0, time.UTC)

	today := &ScheduledSession{Status: ScheduledSessionPlanned, ScheduledDate: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)}
	assert.False(t, today.IsMissed(now, ny), "today's session is not missed yet")

	yesterday := &ScheduledSession{Status: ScheduledSessionPlanned, ScheduledDate: time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC)}
	assert.True(t, yesterday.IsMissed(now, ny))
}

func TestBuildScheduledSessions_ExplicitRestDayEmitsNothing(t *testing.T) {
	a, c, tr := uuid.New(), uuid.New(), uuid.New()
	rMon := uuid.New()

	// Mon 2026-06-01: Monday trains, Wednesday is an explicit rest row with a note-less slot.
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	weeks := []ProgramWeek{{Days: []ProgramDay{routineDay(time.Monday, rMon), restDay(time.Wednesday)}}}

	sessions, err := BuildScheduledSessions(a, c, tr, weeks, nil, start, 1)
	require.NoError(t, err)
	require.Len(t, sessions, 1)
	assert.Equal(t, time.Monday, sessions[0].ScheduledDate.Weekday())
}
