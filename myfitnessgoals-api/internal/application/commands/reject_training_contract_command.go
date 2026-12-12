package commands

import "github.com/google/uuid"

type RejectTrainingContractCommand struct {
	TrainingContractId uuid.UUID
}
