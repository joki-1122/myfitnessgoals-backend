package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateChatRequest struct {
	ParticipantId uuid.UUID `json:"participant_id"`
}

func (r *CreateChatRequest) ToCreateChatCommand() *commands.CreateChatCommand {
	return &commands.CreateChatCommand{
		ParticipantId: r.ParticipantId,
	}
}
