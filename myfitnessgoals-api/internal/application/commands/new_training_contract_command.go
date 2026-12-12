package commands

import (
	"github.com/google/uuid"
)

type NewTrainingContractCommand struct {
	StartDate string
	EndDate   string
	TrainerId uuid.UUID
	ClientId  uuid.UUID
	AuthToken string
}
