package requests

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type CreateProgramRequest struct {
	Title         string               `json:"title"`
	Description   *string              `json:"description,omitempty"`
	ClientId      *string              `json:"client_id,omitempty"`
	DurationWeeks int                  `json:"duration_weeks"`
	WeekTemplates []ProgramWeekRequest `json:"week_templates"`
}

func (r *CreateProgramRequest) ToCommand() (commands.CreateProgramCommand, error) {
	var clientId *uuid.UUID
	if r.ClientId != nil && *r.ClientId != "" {
		parsed, err := uuid.Parse(*r.ClientId)
		if err != nil {
			return commands.CreateProgramCommand{}, errors.NewInvalidUUIDError("client_id", err)
		}
		clientId = &parsed
	}

	weekTemplates, err := toProgramWeekCommands(r.WeekTemplates)
	if err != nil {
		return commands.CreateProgramCommand{}, err
	}

	return commands.CreateProgramCommand{
		Title:         r.Title,
		Description:   r.Description,
		ClientId:      clientId,
		DurationWeeks: r.DurationWeeks,
		WeekTemplates: weekTemplates,
	}, nil
}
