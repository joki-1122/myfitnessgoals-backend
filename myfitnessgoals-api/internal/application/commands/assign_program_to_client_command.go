package commands

import "github.com/google/uuid"

type AssignProgramToClientCommand struct {
	ProgramId uuid.UUID
	ClientId  uuid.UUID
}
