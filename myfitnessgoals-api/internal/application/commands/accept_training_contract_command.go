package commands

import "github.com/google/uuid"

type AcceptTrainingContractCommand struct {
	TrainingContractId uuid.UUID
}
