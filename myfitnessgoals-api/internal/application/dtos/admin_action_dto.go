package dtos

import (
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

type AdminActionDto struct {
	Id         string    `json:"id"`
	AdminEmail string    `json:"admin_email"`
	ActionType string    `json:"action_type"`
	TargetId   string    `json:"target_id"`
	TargetType string    `json:"target_type"`
	Metadata   string    `json:"metadata"`
	CreatedAt  time.Time `json:"created_at"`
}

func ToAdminActionDto(entity *entities.AdminAction) *AdminActionDto {
	return &AdminActionDto{
		Id:         entity.Id.String(),
		AdminEmail: entity.AdminEmail,
		ActionType: entity.ActionType,
		TargetId:   entity.TargetId.String(),
		TargetType: entity.TargetType,
		Metadata:   entity.Metadata,
		CreatedAt:  entity.CreatedAt,
	}
}

func ToAdminActionDTOs(actions []entities.AdminAction) []AdminActionDto {
	dtos := make([]AdminActionDto, len(actions))
	for i, a := range actions {
		dtos[i] = AdminActionDto{
			Id:         a.Id.String(),
			AdminEmail: a.AdminEmail,
			ActionType: a.ActionType,
			TargetId:   a.TargetId.String(),
			TargetType: a.TargetType,
			Metadata:   a.Metadata,
			CreatedAt:  a.CreatedAt,
		}
	}
	return dtos
}
