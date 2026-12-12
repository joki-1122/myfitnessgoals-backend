package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ChatDto struct {
	Id        uuid.UUID `json:"id"`
	ClientId  uuid.UUID `json:"client_id"`
	TrainerId uuid.UUID `json:"trainer_id"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsDeleted bool      `json:"is_deleted"`

	Messages []MessageDto `json:"messages"`
}

func ToChatDTOs(items []entities.Chat) []ChatDto {
	dTOs := make([]ChatDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToChatDto(&items[i]))
	}

	return dTOs
}

func ToChatDto(entity *entities.Chat) *ChatDto {
	return &ChatDto{
		Id:        entity.Id,
		ClientId:  entity.ClientId,
		TrainerId: entity.TrainerId,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		IsDeleted: entity.DeletedAt != nil,
		Messages:  ToMessageDTOs(entity.Messages),
	}
}
