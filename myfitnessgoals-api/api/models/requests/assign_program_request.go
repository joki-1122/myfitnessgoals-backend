package requests

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type AssignProgramRequest struct {
	ClientId string `json:"client_id"`
}

func (r *AssignProgramRequest) ToCommand(programId uuid.UUID) (commands.AssignProgramToClientCommand, error) {
	clientId, err := uuid.Parse(r.ClientId)
	if err != nil {
		return commands.AssignProgramToClientCommand{}, errors.NewInvalidUUIDError("client_id", err)
	}

	return commands.AssignProgramToClientCommand{
		ProgramId: programId,
		ClientId:  clientId,
	}, nil
}
