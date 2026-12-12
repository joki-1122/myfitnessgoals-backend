package entities

import (
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func routineDayCmd(weekday time.Weekday, routineId uuid.UUID) commands.ProgramDayCommand {
	return commands.ProgramDayCommand{Weekday: int(weekday), SlotType: string(ProgramDaySlotRoutine), RoutineId: &routineId}
}

func restDayCmd(weekday time.Weekday) commands.ProgramDayCommand {
	return commands.ProgramDayCommand{Weekday: int(weekday), SlotType: string(ProgramDaySlotRest)}
}

func weekCmd(days ...commands.ProgramDayCommand) commands.ProgramWeekCommand {
	return commands.ProgramWeekCommand{Days: days}
}

func TestNewProgram(t *testing.T) {
	trainer := uuid.New()
	client := uuid.New()
	r1, r2, r3 := uuid.New(), uuid.New(), uuid.New()

	tests := []struct {
		name          string
		title         string
		userId        *uuid.UUID
		createdBy     uuid.UUID
		durationWeeks int
		weekTemplates []commands.ProgramWeekCommand
		wantErr       bool
	}{
		{
			name: "valid master program", title: "PPL", userId: nil, createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Wednesday, r2), routineDayCmd(time.Friday, r3))},
			wantErr:       false,
		},
		{
			name: "valid client copy", title: "PPL", userId: &client, createdBy: trainer, durationWeeks: 6,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
			wantErr:       false,
		},
		{
			name: "explicit rest day with a note is allowed", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), restDayCmd(time.Tuesday))},
			wantErr:       false,
		},
		{
			name: "empty title", title: "", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
			wantErr:       true,
		},
		{
			name: "nil createdBy", title: "PPL", createdBy: uuid.Nil, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
			wantErr:       true,
		},
		{
			name: "zero duration", title: "PPL", createdBy: trainer, durationWeeks: 0,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
			wantErr:       true,
		},
		{
			name: "negative duration", title: "PPL", createdBy: trainer, durationWeeks: -1,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
			wantErr:       true,
		},
		{
			name: "no week templates", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: nil,
			wantErr:       true,
		},
		{
			name: "all-rest program", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(restDayCmd(time.Monday), restDayCmd(time.Tuesday))},
			wantErr:       true,
		},
		{
			name: "duplicate weekday within a week", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Monday, r2))},
			wantErr:       true,
		},
		{
			name: "routine slot missing routine id", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(commands.ProgramDayCommand{Weekday: int(time.Monday), SlotType: string(ProgramDaySlotRoutine)})},
			wantErr:       true,
		},
		{
			name: "rest slot with a routine id", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), commands.ProgramDayCommand{Weekday: int(time.Tuesday), SlotType: string(ProgramDaySlotRest), RoutineId: &r2})},
			wantErr:       true,
		},
		{
			name: "invalid slot type", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(commands.ProgramDayCommand{Weekday: int(time.Monday), SlotType: "nap"})},
			wantErr:       true,
		},
		{
			name: "invalid weekday", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(commands.ProgramDayCommand{Weekday: 9, SlotType: string(ProgramDaySlotRoutine), RoutineId: &r1})},
			wantErr:       true,
		},
		{
			name: "invalid userId (nil uuid)", title: "PPL", userId: &uuid.Nil, createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))},
			wantErr:       true,
		},
		{
			name: "a single all-rest week template is allowed (deload week)", title: "PPL", createdBy: trainer, durationWeeks: 4,
			weekTemplates: []commands.ProgramWeekCommand{
				weekCmd(routineDayCmd(time.Monday, r1)),
				weekCmd(restDayCmd(time.Monday)),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := NewProgram(tt.title, nil, tt.userId, tt.createdBy, tt.durationWeeks, tt.weekTemplates)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, program)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, program)
			assert.NotEqual(t, uuid.Nil, program.Id)
			assert.Equal(t, tt.title, program.Title)
			assert.Equal(t, tt.createdBy, program.CreatedBy)
			assert.Equal(t, tt.durationWeeks, program.DurationWeeks)
			require.Len(t, program.WeekTemplates, len(tt.weekTemplates))

			// WeekIndex assigned by position and ProgramId/ProgramWeekId back-referenced.
			for i, week := range program.WeekTemplates {
				assert.Equal(t, i, week.WeekIndex)
				assert.Equal(t, program.Id, week.ProgramId)
				assert.NotEqual(t, uuid.Nil, week.Id)
				for _, day := range week.Days {
					assert.Equal(t, week.Id, day.ProgramWeekId)
					assert.NotEqual(t, uuid.Nil, day.Id)
				}
			}
		})
	}
}

func TestNewProgram_LoadModifierPercentValidation(t *testing.T) {
	trainer := uuid.New()
	r1 := uuid.New()

	intPtr := func(v int) *int { return &v }

	tests := []struct {
		name     string
		modifier *int
		wantErr  bool
	}{
		{name: "nil is unset, always valid", modifier: nil, wantErr: false},
		{name: "zero is explicit no-adjustment, valid", modifier: intPtr(0), wantErr: false},
		{name: "lower bound -100 is valid", modifier: intPtr(-100), wantErr: false},
		{name: "upper bound 100 is valid", modifier: intPtr(100), wantErr: false},
		{name: "-101 is out of range", modifier: intPtr(-101), wantErr: true},
		{name: "101 is out of range", modifier: intPtr(101), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			week := weekCmd(routineDayCmd(time.Monday, r1))
			week.LoadModifierPercent = tt.modifier

			program, err := NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{week})

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, program)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, program)
			assert.Equal(t, tt.modifier, program.WeekTemplates[0].LoadModifierPercent)
		})
	}
}

func TestProgram_Update(t *testing.T) {
	trainer := uuid.New()
	r1, r2 := uuid.New(), uuid.New()
	description := "Strength block"
	program, err := NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
	require.NoError(t, err)

	// Valid update replaces title, description, duration, and week templates.
	err = program.Update("Upper/Lower", &description, 8, []commands.ProgramWeekCommand{
		weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Thursday, r2)),
	})
	require.NoError(t, err)
	assert.Equal(t, "Upper/Lower", program.Title)
	require.NotNil(t, program.Description)
	assert.Equal(t, description, *program.Description)
	assert.Equal(t, 8, program.DurationWeeks)
	require.Len(t, program.WeekTemplates, 1)
	require.Len(t, program.WeekTemplates[0].Days, 2)

	// Invalid updates are rejected and leave prior state untouched.
	beforeTitle := program.Title
	assert.Error(t, program.Update("", nil, 8, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))}))
	assert.Error(t, program.Update("X", nil, 0, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))}))
	assert.Error(t, program.Update("X", nil, 8, nil))
	assert.Error(t, program.Update("X", nil, 8, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Monday, r2))}))
	assert.Equal(t, beforeTitle, program.Title, "a rejected update must not mutate the program")
}

func TestProgram_SoftDeleteAndFilter(t *testing.T) {
	trainer := uuid.New()
	r1, r2 := uuid.New(), uuid.New()
	program, err := NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{
		weekCmd(routineDayCmd(time.Monday, r1), routineDayCmd(time.Wednesday, r2)),
	})
	require.NoError(t, err)

	program.SoftDelete()
	require.NotNil(t, program.DeletedAt)
	for _, week := range program.WeekTemplates {
		assert.NotNil(t, week.DeletedAt)
		for _, day := range week.Days {
			assert.NotNil(t, day.DeletedAt)
		}
	}

	program.FilterDeleted()
	assert.Empty(t, program.WeekTemplates, "soft-deleted week templates should be filtered out")
}

func TestProgram_IsTemplate(t *testing.T) {
	trainer := uuid.New()
	client := uuid.New()
	r1 := uuid.New()

	template, err := NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
	require.NoError(t, err)
	assert.True(t, template.IsTemplate())

	clientCopy, err := NewProgram("PPL", nil, &client, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
	require.NoError(t, err)
	assert.False(t, clientCopy.IsTemplate())
}
