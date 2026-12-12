package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"
	"time"

	"github.com/google/uuid"
)

type ClientDto struct {
	Id                  uuid.UUID `json:"id"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	Sex                 string    `json:"sex"`
	WeightInGrams       int32     `json:"weight_in_grams"`
	HeightInMillimeters int32     `json:"height_in_millimeters"`
	DateOfBirth         string    `json:"date_of_birth"`
	UpdatedAt           time.Time `json:"updated_at"`
	CreatedAt           time.Time `json:"created_at"`
	IsDeleted           bool      `json:"is_deleted"`
	UnitSystem          string    `json:"unit_system"`

	// LastActiveAt is set only when a trainer views their assigned clients (see
	// ToTrainingContractDto). It is a pointer with omitempty so it is absent — not a
	// zero timestamp — on the client-self and mobile-sync paths, keeping engagement
	// data trainer-only.
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`

	Assets []AccountAssetDto `json:"assets"`
}

func ToClientDTOs(items []entities.Client) []ClientDto {
	dTOs := make([]ClientDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToClientDto(&items[i]))
	}

	return dTOs
}

func ToClientDto(entity *entities.Client) *ClientDto {
	unitSystem := entities.UnitSystemMetric
	if entity.Account != nil && entity.Account.UnitSystem != "" {
		unitSystem = entity.Account.UnitSystem
	}
	return &ClientDto{
		Id:                  entity.Id,
		FirstName:           entity.FirstName,
		LastName:            entity.LastName,
		Sex:                 string(entity.Sex),
		WeightInGrams:       int32(entity.WeightInGrams),
		HeightInMillimeters: int32(entity.HeightInMillimeters),
		DateOfBirth:         time.Time(entity.DateOfBirth).Format(utils.DateOnlyLayout),
		CreatedAt:           entity.CreatedAt,
		UpdatedAt:           entity.UpdatedAt,
		IsDeleted:           entity.IsDeleted(),
		UnitSystem:          unitSystem,
		Assets: func() []AccountAssetDto {
			if entity.Account != nil {
				return ToAccountAssetDTOs(entity.Account.Assets)
			}
			return []AccountAssetDto{}
		}(),
	}
}

type ClientPublicDto struct {
	Id        uuid.UUID         `json:"id"`
	FirstName string            `json:"first_name"`
	LastName  string            `json:"last_name"`
	Assets    []AccountAssetDto `json:"assets"`
}

func ToClientPublicDto(entity *entities.Client) *ClientPublicDto {
	return &ClientPublicDto{
		Id:        entity.Id,
		FirstName: entity.FirstName,
		LastName:  entity.LastName,
		Assets: func() []AccountAssetDto {
			if entity.Account != nil {
				return ToAccountAssetDTOs(entity.Account.Assets)
			}
			return []AccountAssetDto{}
		}(),
	}
}
