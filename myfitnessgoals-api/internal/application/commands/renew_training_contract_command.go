package commands

import "github.com/google/uuid"

// RenewTrainingContractCommand asks the other party to continue an active
// contract from its end date until EndDate (DD-MM-YYYY).
type RenewTrainingContractCommand struct {
	TrainingContractId uuid.UUID
	EndDate            string
}
