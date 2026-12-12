package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateClientReadinessEntryRequest struct {
	SleepQuality  int     `json:"sleep_quality"`
	SorenessLevel int     `json:"soreness_level"`
	StressLevel   int     `json:"stress_level"`
	EnergyLevel   int     `json:"energy_level"`
	Notes         string  `json:"notes"`
	RecordedAt    *string `json:"recorded_at"`
}

func (r *CreateClientReadinessEntryRequest) ToCommand(clientID uuid.UUID) (*commands.CreateClientReadinessEntryCommand, error) {
	var recordedAt time.Time
	if r.RecordedAt != nil && *r.RecordedAt != "" {
		parsed, err := parseAnalyticsDate(*r.RecordedAt)
		if err != nil {
			return nil, err
		}
		recordedAt = parsed
	}

	return &commands.CreateClientReadinessEntryCommand{
		ClientID:      clientID,
		SleepQuality:  r.SleepQuality,
		SorenessLevel: r.SorenessLevel,
		StressLevel:   r.StressLevel,
		EnergyLevel:   r.EnergyLevel,
		Notes:         r.Notes,
		RecordedAt:    recordedAt,
	}, nil
}
