package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProgramAssignment(t *testing.T) {
	program, client, trainer := uuid.New(), uuid.New(), uuid.New()

	a, err := NewProgramAssignment(program, client, trainer)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, a.Id)
	assert.Equal(t, ProgramAssignmentPendingSelection, a.Status)
	assert.Equal(t, program, a.ProgramId)
	assert.Equal(t, client, a.ClientId)
	assert.Equal(t, trainer, a.TrainerId)

	_, err = NewProgramAssignment(uuid.Nil, client, trainer)
	assert.Error(t, err)
	_, err = NewProgramAssignment(program, uuid.Nil, trainer)
	assert.Error(t, err)
	_, err = NewProgramAssignment(program, client, uuid.Nil)
	assert.Error(t, err)
}

func TestProgramAssignment_Schedule(t *testing.T) {
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	t.Run("pending transitions to active", func(t *testing.T) {
		a, _ := NewProgramAssignment(uuid.New(), uuid.New(), uuid.New())
		err := a.Schedule(start, "Europe/Zagreb")
		require.NoError(t, err)
		assert.Equal(t, ProgramAssignmentActive, a.Status)
		require.NotNil(t, a.StartDate)
		assert.Equal(t, start, *a.StartDate)
		assert.Equal(t, "Europe/Zagreb", a.ClientTimezone)
	})

	t.Run("scheduling twice is a conflict", func(t *testing.T) {
		a, _ := NewProgramAssignment(uuid.New(), uuid.New(), uuid.New())
		require.NoError(t, a.Schedule(start, "Europe/Zagreb"))
		err := a.Schedule(start, "Europe/Zagreb")
		assert.Error(t, err, "already scheduled")
	})

	t.Run("no timezone is a validation error", func(t *testing.T) {
		a, _ := NewProgramAssignment(uuid.New(), uuid.New(), uuid.New())
		assert.Error(t, a.Schedule(start, ""))
	})
}

// mwfWeekTemplate builds a single week template with routine days on Monday,
// Thursday, and Friday (mirroring "trainer sets 3 trainings a week") and
// implicit rest on every other weekday.
func mwfWeekTemplate() []ProgramWeek {
	r1, r2, r3 := uuid.New(), uuid.New(), uuid.New()
	return []ProgramWeek{
		{
			Days: []ProgramDay{
				{Weekday: time.Monday, SlotType: ProgramDaySlotRoutine, RoutineId: &r1},
				{Weekday: time.Thursday, SlotType: ProgramDaySlotRoutine, RoutineId: &r2},
				{Weekday: time.Friday, SlotType: ProgramDaySlotRoutine, RoutineId: &r3},
			},
		},
	}
}

func activeAssignment(t *testing.T) *ProgramAssignment {
	t.Helper()
	a, err := NewProgramAssignment(uuid.New(), uuid.New(), uuid.New())
	require.NoError(t, err)
	require.NoError(t, a.Schedule(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), "Europe/Zagreb"))
	return a
}

func TestProgramAssignment_MoveTrainingDay(t *testing.T) {
	t.Run("happy path: move Friday to Saturday", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		err := a.MoveTrainingDay(weeks, time.Friday, time.Saturday)
		require.NoError(t, err)
		assert.Equal(t, time.Saturday, a.WeekdayOverrides[time.Friday])
	})

	t.Run("rejects moving onto a day that already trains", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		err := a.MoveTrainingDay(weeks, time.Friday, time.Monday)
		assert.Error(t, err)
	})

	t.Run("rejects moving a weekday that never trains", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		err := a.MoveTrainingDay(weeks, time.Tuesday, time.Saturday)
		assert.Error(t, err)
	})

	t.Run("rejects moving to the same weekday", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		err := a.MoveTrainingDay(weeks, time.Friday, time.Friday)
		assert.Error(t, err)
	})

	t.Run("rejects an out-of-range weekday", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		assert.Error(t, a.MoveTrainingDay(weeks, time.Friday, time.Weekday(9)))
		assert.Error(t, a.MoveTrainingDay(weeks, time.Weekday(-1), time.Saturday))
	})

	t.Run("requires an active assignment", func(t *testing.T) {
		a, err := NewProgramAssignment(uuid.New(), uuid.New(), uuid.New())
		require.NoError(t, err)
		weeks := mwfWeekTemplate()

		err = a.MoveTrainingDay(weeks, time.Friday, time.Saturday)
		assert.Error(t, err)
	})

	t.Run("chained move re-keys off the original weekday instead of compounding", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		require.NoError(t, a.MoveTrainingDay(weeks, time.Friday, time.Saturday))
		require.NoError(t, a.MoveTrainingDay(weeks, time.Saturday, time.Sunday))

		assert.Equal(t, time.Sunday, a.WeekdayOverrides[time.Friday])
		_, stillHasSaturdayKey := a.WeekdayOverrides[time.Saturday]
		assert.False(t, stillHasSaturdayKey, "override must stay keyed by the original template weekday")
	})

	t.Run("moving back to the template's own day clears the override", func(t *testing.T) {
		a := activeAssignment(t)
		weeks := mwfWeekTemplate()

		require.NoError(t, a.MoveTrainingDay(weeks, time.Friday, time.Saturday))
		require.NoError(t, a.MoveTrainingDay(weeks, time.Saturday, time.Friday))

		assert.Empty(t, a.WeekdayOverrides)
	})

	t.Run("toWeekday collision is checked across every week template", func(t *testing.T) {
		a := activeAssignment(t)
		r1, r2 := uuid.New(), uuid.New()
		weeks := []ProgramWeek{
			{Days: []ProgramDay{{Weekday: time.Monday, SlotType: ProgramDaySlotRoutine, RoutineId: &r1}}},
			{Days: []ProgramDay{{Weekday: time.Saturday, SlotType: ProgramDaySlotRoutine, RoutineId: &r2}}},
		}

		// Saturday trains only in week 2's template, but the move must still be
		// rejected since it could collide once that template is active.
		err := a.MoveTrainingDay(weeks, time.Monday, time.Saturday)
		assert.Error(t, err)
	})
}

func TestProgramAssignment_Cancel(t *testing.T) {
	for _, status := range []ProgramAssignmentStatus{ProgramAssignmentPendingSelection, ProgramAssignmentActive} {
		t.Run("cancels from "+string(status), func(t *testing.T) {
			a := &ProgramAssignment{Status: status}
			require.NoError(t, a.Cancel())
			assert.Equal(t, ProgramAssignmentCancelled, a.Status)
			assert.False(t, a.UpdatedAt.IsZero())
		})
	}

	for _, status := range []ProgramAssignmentStatus{ProgramAssignmentCompleted, ProgramAssignmentCancelled} {
		t.Run("rejects "+string(status), func(t *testing.T) {
			a := &ProgramAssignment{Status: status}
			require.Error(t, a.Cancel())
			assert.Equal(t, status, a.Status, "status must not change on a rejected cancel")
		})
	}
}
