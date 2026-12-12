package requests

// ChangeTrainingContractEndDateRequest: an empty end_date makes the contract ongoing.
type ChangeTrainingContractEndDateRequest struct {
	EndDate string `json:"end_date"`
}
