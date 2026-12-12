package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"
	"time"

	"github.com/google/uuid"
)

type TrainingContractDto struct {
	Id        uuid.UUID `json:"id"`
	ClientId  uuid.UUID `json:"client_id"`
	TrainerId uuid.UUID `json:"trainer_id"`
	StartDate string    `json:"start_date"`
	// EndDate is "" for an ongoing contract; kept a string (not null) because
	// released mobile builds decode it as a non-null String.
	EndDate        string     `json:"end_date"`
	IsOngoing      bool       `json:"is_ongoing"`
	ContractStatus string     `json:"contract_status"`
	InitiatedBy    string     `json:"initiated_by"`
	RenewedFromId  *uuid.UUID `json:"renewed_from_id"`
	// Renewal is the pending or scheduled renewal of this contract. Set by the
	// contract list only; sync clients derive it from renewed_from_id.
	Renewal   *TrainingContractRenewalDto `json:"renewal,omitempty"`
	UpdatedAt time.Time                   `json:"updated_at"`
	CreatedAt time.Time                   `json:"created_at"`
	IsDeleted bool                        `json:"is_deleted"`
	Client    *ClientDto                  `json:"client,omitempty"`
	Trainer   *TrainerDto                 `json:"trainer,omitempty"`
}

func ToTrainingContractDTOs(contracts []entities.TrainingContract) []TrainingContractDto {
	dTOs := make([]TrainingContractDto, 0, len(contracts))

	for i := range contracts {
		dto := ToTrainingContractDto(&contracts[i], "")
		dTOs = append(dTOs, dto)
	}

	return dTOs
}

func ToTrainingContractDTOsWithUserType(contracts []entities.TrainingContract, userType string) []TrainingContractDto {
	dTOs := make([]TrainingContractDto, 0, len(contracts))

	for i := range contracts {
		dto := ToTrainingContractDto(&contracts[i], userType)
		dTOs = append(dTOs, dto)
	}

	return dTOs
}

func ToTrainingContractDto(c *entities.TrainingContract, userType string) TrainingContractDto {
	dto := TrainingContractDto{
		Id:             c.Id,
		ClientId:       c.ClientId,
		TrainerId:      c.TrainerId,
		StartDate:      time.Time(c.StartDate).Format(utils.DateOnlyLayout),
		EndDate:        formatContractEndDate(c),
		IsOngoing:      c.IsOngoing(),
		ContractStatus: string(c.ContractStatus),
		InitiatedBy:    c.InitiatedBy,
		RenewedFromId:  c.RenewedFromId,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
		IsDeleted:      c.DeletedAt != nil,
	}

	// For trainers, include client info (the other party)
	// For clients, include trainer info (the other party)
	// If userType is empty, include both for backward compatibility
	if userType == "" || userType == "trainer" {
		if c.Client.Id != uuid.Nil {
			dto.Client = ToClientDto(&c.Client)
			// Expose the client's last activity ONLY to a trainer viewing their assigned
			// clients. The empty-userType path feeds the mobile sync payload, and the
			// "client" path serializes the trainer (not the client), so neither carries
			// it — keeping engagement data trainer-only.
			if userType == "trainer" && c.Client.Account != nil {
				lastActive := c.Client.Account.LastActiveAt
				dto.Client.LastActiveAt = &lastActive
			}
		}
	}

	if userType == "" || userType == "client" {
		if c.Trainer.Id != uuid.Nil {
			dto.Trainer = ToTrainerDto(&c.Trainer)
		}
	}

	return dto
}

// TrainingContractRenewalDto summarises a renewal that has not started yet.
// It starts on the end date of the contract it is attached to.
type TrainingContractRenewalDto struct {
	Id             uuid.UUID `json:"id"`
	ContractStatus string    `json:"contract_status"`
	EndDate        string    `json:"end_date"`
	IsOngoing      bool      `json:"is_ongoing"`
}

func ToTrainingContractRenewalDto(renewal *entities.TrainingContract) *TrainingContractRenewalDto {
	return &TrainingContractRenewalDto{
		Id:             renewal.Id,
		ContractStatus: string(renewal.ContractStatus),
		EndDate:        formatContractEndDate(renewal),
		IsOngoing:      renewal.IsOngoing(),
	}
}

func formatContractEndDate(c *entities.TrainingContract) string {
	if c.IsOngoing() {
		return ""
	}
	return time.Time(*c.EndDate).Format(utils.DateOnlyLayout)
}
