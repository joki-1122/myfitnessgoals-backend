package entities

import (
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProgram_ChangesSchedule(t *testing.T) {
	trainer := uuid.New()
	r1, r2, r3 := uuid.New(), uuid.New(), uuid.New()
	note := "go light"
	other := "go heavy"
	minus := -20
	label := "Deload"

	base := func() []commands.ProgramWeekCommand {
		rest := restDayCmd(time.Wednesday)
		rest.Notes = &note
		return []commands.ProgramWeekCommand{
			weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Friday, r2), rest),
			weekCmd(routineDayCmd(time.Monday, r1)),
		}
	}
	program := func() *Program {
		p, err := NewProgram("PPL", nil, nil, trainer, 8, base())
		require.NoError(t, err)
		return p
	}

	tests := []struct {
		name     string
		duration int
		weeks    func() []commands.ProgramWeekCommand
		want     bool
	}{
		{"identical update", 8, base, false},
		{"days in a different order", 8, func() []commands.ProgramWeekCommand {
			w := base()
			d := w[0].Days
			w[0].Days = []commands.ProgramDayCommand{d[2], d[1], d[0]}
			return w
		}, false},
		{"only a week label changes", 8, func() []commands.ProgramWeekCommand {
			w := base()
			w[1].Label = &label
			return w
		}, false},
		{"longer block", 10, base, true},
		{"routine swapped on a day", 8, func() []commands.ProgramWeekCommand {
			w := base()
			w[0].Days[1] = routineDayCmd(time.Friday, r3)
			return w
		}, true},
		{"training day moved", 8, func() []commands.ProgramWeekCommand {
			w := base()
			w[0].Days[1] = routineDayCmd(time.Saturday, r2)
			return w
		}, true},
		{"day note edited", 8, func() []commands.ProgramWeekCommand {
			w := base()
			w[0].Days[2].Notes = &other
			return w
		}, true},
		{"week added", 8, func() []commands.ProgramWeekCommand {
			return append(base(), weekCmd(routineDayCmd(time.Tuesday, r1)))
		}, true},
		{"weeks reordered", 8, func() []commands.ProgramWeekCommand {
			w := base()
			return []commands.ProgramWeekCommand{w[1], w[0]}
		}, true},
		{"load modifier set", 8, func() []commands.ProgramWeekCommand {
			w := base()
			w[1].LoadModifierPercent = &minus
			return w
		}, true},
		{"deload flag set", 8, func() []commands.ProgramWeekCommand {
			w := base()
			w[1].IsDeload = true
			return w
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, program().ChangesSchedule(tt.duration, tt.weeks()))
		})
	}

	t.Run("soft-deleted rows are ignored", func(t *testing.T) {
		p := program()
		now := time.Now().UTC()
		p.WeekTemplates = append(p.WeekTemplates, ProgramWeek{WeekIndex: 9, DeletedAt: &now})
		p.WeekTemplates[0].Days = append(p.WeekTemplates[0].Days, ProgramDay{Weekday: time.Sunday, SlotType: ProgramDaySlotRoutine, RoutineId: &r3, DeletedAt: &now})
		assert.False(t, p.ChangesSchedule(8, base()))
	})
}
