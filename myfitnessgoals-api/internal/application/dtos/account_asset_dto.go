package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type AccountAssetDto struct {
	Id        string    `json:"id"`
	Url       string    `json:"url"`
	AccountId uuid.UUID `json:"account_id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

func ToAccountAssetDTOs(items []entities.AccountAsset) []AccountAssetDto {
	dTOs := make([]AccountAssetDto, 0, len(items))

	for _, entity := range items {
		dTOs = append(dTOs, *ToAccountAssetDto(&entity))
	}

	return dTOs
}

func ToAccountAssetDto(entity *entities.AccountAsset) *AccountAssetDto {
	return &AccountAssetDto{
		Id:        entity.Id.String(),
		Url:       entity.Url,
		AccountId: entity.AccountId,
		Type:      string(entity.Type),
		CreatedAt: entity.CreatedAt,
	}
}
