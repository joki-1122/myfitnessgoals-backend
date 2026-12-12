package commands

import "github.com/google/uuid"

type WithdrawTrainingContractCommand struct {
	TrainingContractId uuid.UUID
}
