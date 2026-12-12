package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateClientGoalPhaseRequest struct {
	Phase     string  `json:"phase"`
	StartDate string  `json:"start_date"`
	EndDate   *string `json:"end_date"`
	Notes     string  `json:"notes"`
}

func (r *CreateClientGoalPhaseRequest) ToCommand(clientID uuid.UUID) (*commands.CreateClientGoalPhaseCommand, error) {
	start, err := parseAnalyticsDate(r.StartDate)
	if err != nil {
		return nil, err
	}

	var endDate *time.Time
	if r.EndDate != nil && *r.EndDate != "" {
		parsed, err := parseAnalyticsDate(*r.EndDate)
		if err != nil {
			return nil, err
		}
		endDate = &parsed
	}

	return &commands.CreateClientGoalPhaseCommand{
		ClientID:  clientID,
		Phase:     r.Phase,
		StartDate: start,
		EndDate:   endDate,
		Notes:     r.Notes,
	}, nil
}
