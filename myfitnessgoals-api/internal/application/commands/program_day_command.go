package commands

import "github.com/google/uuid"

// ProgramDayCommand is one weekday's slot within a ProgramWeekCommand. Weekday
// is 0=Sunday..6=Saturday. SlotType is "routine" or "rest"; RoutineId is
// required for "routine" and must be nil for "rest".
type ProgramDayCommand struct {
	Weekday   int
	SlotType  string
	RoutineId *uuid.UUID
	Notes     *string
}

// ProgramWeekCommand is one week template in a program's repeating pattern.
// Only weekdays that are training days (or carry a note) need a Days entry —
// any weekday with no entry is implicitly rest.
type ProgramWeekCommand struct {
	Label               *string
	LoadModifierPercent *int
	IsDeload            bool
	Days                []ProgramDayCommand
}
