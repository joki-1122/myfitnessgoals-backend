package commands

import "github.com/google/uuid"

type UpdateProgramCommand struct {
	Id            uuid.UUID
	Title         string
	Description   *string
	DurationWeeks int
	WeekTemplates []ProgramWeekCommand // replaces existing
}
