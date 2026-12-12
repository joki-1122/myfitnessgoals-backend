package entities

import (
	"time"

	"github.com/google/uuid"
)

type AdminAction struct {
	Id         uuid.UUID
	AdminEmail string
	ActionType string
	TargetId   uuid.UUID
	TargetType string
	Metadata   string
	CreatedAt  time.Time
}

func NewAdminAction(adminEmail, actionType string, targetId uuid.UUID, targetType, metadata string) *AdminAction {
	return &AdminAction{
		Id:         uuid.New(),
		AdminEmail: adminEmail,
		ActionType: actionType,
		TargetId:   targetId,
		TargetType: targetType,
		Metadata:   metadata,
		CreatedAt:  time.Now().UTC(),
	}
}
