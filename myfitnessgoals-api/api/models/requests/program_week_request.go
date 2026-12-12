package requests

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

// ProgramDayRequest is one weekday's slot within a ProgramWeekRequest. Only
// training days (or days carrying a note) need an entry — any weekday with no
// entry is implicitly rest.
type ProgramDayRequest struct {
	Weekday   int     `json:"weekday"`
	SlotType  string  `json:"slot_type"`
	RoutineId *string `json:"routine_id,omitempty"`
	Notes     *string `json:"notes,omitempty"`
}

// ProgramWeekRequest is one week template in a program's repeating pattern.
type ProgramWeekRequest struct {
	Label               *string             `json:"label,omitempty"`
	LoadModifierPercent *int                `json:"load_modifier_percent,omitempty"`
	IsDeload            bool                `json:"is_deload"`
	Days                []ProgramDayRequest `json:"days"`
}

// toProgramWeekCommands is shared by CreateProgramRequest and
// UpdateProgramRequest to convert the wire shape into command input.
func toProgramWeekCommands(weeks []ProgramWeekRequest) ([]commands.ProgramWeekCommand, error) {
	result := make([]commands.ProgramWeekCommand, 0, len(weeks))
	for _, w := range weeks {
		days := make([]commands.ProgramDayCommand, 0, len(w.Days))
		for _, d := range w.Days {
			var routineId *uuid.UUID
			if d.RoutineId != nil && *d.RoutineId != "" {
				parsed, err := uuid.Parse(*d.RoutineId)
				if err != nil {
					return nil, errors.NewInvalidUUIDError("routine_id", err)
				}
				routineId = &parsed
			}
			days = append(days, commands.ProgramDayCommand{
				Weekday:   d.Weekday,
				SlotType:  d.SlotType,
				RoutineId: routineId,
				Notes:     d.Notes,
			})
		}
		result = append(result, commands.ProgramWeekCommand{
			Label:               w.Label,
			LoadModifierPercent: w.LoadModifierPercent,
			IsDeload:            w.IsDeload,
			Days:                days,
		})
	}
	return result, nil
}
