package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type UpdateProgramRequest struct {
	Title         string               `json:"title"`
	Description   *string              `json:"description,omitempty"`
	DurationWeeks int                  `json:"duration_weeks"`
	WeekTemplates []ProgramWeekRequest `json:"week_templates"`
}

func (r *UpdateProgramRequest) ToCommand(id uuid.UUID) (commands.UpdateProgramCommand, error) {
	weekTemplates, err := toProgramWeekCommands(r.WeekTemplates)
	if err != nil {
		return commands.UpdateProgramCommand{}, err
	}

	return commands.UpdateProgramCommand{
		Id:            id,
		Title:         r.Title,
		Description:   r.Description,
		DurationWeeks: r.DurationWeeks,
		WeekTemplates: weekTemplates,
	}, nil
}
