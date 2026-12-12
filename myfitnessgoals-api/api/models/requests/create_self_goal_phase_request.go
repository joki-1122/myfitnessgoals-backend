package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateSelfGoalPhaseRequest struct {
	Phase     string  `json:"phase"`
	StartDate string  `json:"start_date"`
	EndDate   *string `json:"end_date"`
	Notes     string  `json:"notes"`
}

func (r *CreateSelfGoalPhaseRequest) ToCommand(clientID uuid.UUID) (*commands.CreateSelfGoalPhaseCommand, error) {
	return &commands.CreateSelfGoalPhaseCommand{
		ClientID:  clientID,
		Phase:     r.Phase,
		StartDate: r.StartDate,
		EndDate:   r.EndDate,
		Notes:     r.Notes,
	}, nil
}
