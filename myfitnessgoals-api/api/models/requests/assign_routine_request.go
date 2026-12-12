package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type AssignRoutineRequest struct {
	ClientId string `json:"client_id"`
}

func (r *AssignRoutineRequest) ToCommand(routineId uuid.UUID) commands.AssignRoutineToClientCommand {
	clientId, _ := uuid.Parse(r.ClientId)

	return commands.AssignRoutineToClientCommand{
		RoutineId: routineId,
		ClientId:  clientId,
	}
}
