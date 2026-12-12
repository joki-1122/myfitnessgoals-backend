package shared

import (
	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

type CurrentUser struct {
	Id                      uuid.UUID
	Type                    string
	Email                   string
	HasFreeAccess           bool
	CanViewInternalTrainers bool
}

func (c *CurrentUser) IsAccessFree() bool {
	return c.HasFreeAccess || c.Type == entities.ClientAccount
}
