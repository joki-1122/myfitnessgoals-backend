package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type NewTrainingContractRequest struct {
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	TrainerId uuid.UUID `json:"trainer_id"`
	ClientId  uuid.UUID `json:"client_id"`
}

func (r *NewTrainingContractRequest) ToNewTrainingContractCommand() *commands.NewTrainingContractCommand {
	return &commands.NewTrainingContractCommand{
		StartDate: r.StartDate,
		EndDate:   r.EndDate,
		TrainerId: r.TrainerId,
		ClientId:  r.ClientId,
	}
}
