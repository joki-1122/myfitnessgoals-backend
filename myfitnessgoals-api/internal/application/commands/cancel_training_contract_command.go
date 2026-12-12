package commands

import "github.com/google/uuid"

type CancelTrainingContractCommand struct {
	TrainingContractId uuid.UUID
}
