package commands

import "github.com/google/uuid"

type AssignRoutineToClientCommand struct {
	RoutineId uuid.UUID
	ClientId  uuid.UUID
}
