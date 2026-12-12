package commands

import "github.com/google/uuid"

// ChangeTrainingContractEndDateCommand sets the end date (DD-MM-YYYY) of an
// active contract, or makes it ongoing when EndDate is empty.
type ChangeTrainingContractEndDateCommand struct {
	TrainingContractId uuid.UUID
	EndDate            string
}
