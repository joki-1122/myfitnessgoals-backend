package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type ContractStatus string

const (
	Pending   ContractStatus = "pending"
	Active    ContractStatus = "active"
	Completed ContractStatus = "completed"
	Cancelled ContractStatus = "cancelled"
	Rejected  ContractStatus = "rejected"
	// Withdrawn means the sender took back a request before the recipient answered,
	// as opposed to Rejected, where the recipient declined it.
	Withdrawn ContractStatus = "withdrawn"
	// Scheduled is an accepted renewal waiting for the contract it continues
	// to end; it becomes Active on that date.
	Scheduled ContractStatus = "scheduled"
)

func NewContractStatus(status string) (ContractStatus, error) {
	if status != string(Pending) &&
		status != string(Active) &&
		status != string(Scheduled) &&
		status != string(Completed) &&
		status != string(Cancelled) &&
		status != string(Rejected) &&
		status != string(Withdrawn) {
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "contract_status_invalid", map[string]interface{}{
			"value": status,
		})
	}

	return ContractStatus(status), nil
}
