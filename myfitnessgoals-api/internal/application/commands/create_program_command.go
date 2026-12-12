package commands

import "github.com/google/uuid"

type CreateProgramCommand struct {
	Title         string
	Description   *string
	ClientId      *uuid.UUID // optional - set only when authored directly for a client
	DurationWeeks int
	WeekTemplates []ProgramWeekCommand
}
