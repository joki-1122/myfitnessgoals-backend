package dtos

import "github.com/google/uuid"

// TrainerInviteDto is the trainer's own invite: code, shareable link, the
// length of contracts it creates and how many clients joined with it.
type TrainerInviteDto struct {
	Code           string `json:"code"`
	Link           string `json:"link"`
	ContractMonths int    `json:"contract_months"`
	JoinedCount    int    `json:"joined_count"`
}

// UpdateTrainerInviteDto changes the trainer's invite. Fields left out stay
// as they are.
type UpdateTrainerInviteDto struct {
	ContractMonths *int    `json:"contract_months"`
	Code           *string `json:"code"` // personal code (#371)
}

// InvitePublicDto is what anyone with the code may see: who invited them.
type InvitePublicDto struct {
	Code           string    `json:"code"`
	TrainerId      uuid.UUID `json:"trainer_id"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	ContractMonths int       `json:"contract_months"`
	// PortfolioSlug is set only when the trainer's portfolio is published.
	PortfolioSlug *string `json:"portfolio_slug"`
}

// JoinInviteResultDto is returned when a logged-in client joins via a link.
type JoinInviteResultDto struct {
	ContractId uuid.UUID `json:"contract_id"`
	TrainerId  uuid.UUID `json:"trainer_id"`
}
