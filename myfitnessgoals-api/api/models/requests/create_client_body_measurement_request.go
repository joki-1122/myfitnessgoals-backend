package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateClientBodyMeasurementRequest struct {
	WeightInGrams    *int     `json:"weight_in_grams"`
	WaistMillimeters *int     `json:"waist_millimeters"`
	HipMillimeters   *int     `json:"hip_millimeters"`
	BodyFatPercent   *float64 `json:"body_fat_percent"`
	Notes            string   `json:"notes"`
	RecordedAt       *string  `json:"recorded_at"`
}

func (r *CreateClientBodyMeasurementRequest) ToCommand(clientID uuid.UUID) (*commands.CreateClientBodyMeasurementCommand, error) {
	var recordedAt time.Time
	if r.RecordedAt != nil && *r.RecordedAt != "" {
		parsed, err := parseAnalyticsDate(*r.RecordedAt)
		if err != nil {
			return nil, err
		}
		recordedAt = parsed
	}

	return &commands.CreateClientBodyMeasurementCommand{
		ClientID:         clientID,
		WeightInGrams:    r.WeightInGrams,
		WaistMillimeters: r.WaistMillimeters,
		HipMillimeters:   r.HipMillimeters,
		BodyFatPercent:   r.BodyFatPercent,
		Notes:            r.Notes,
		RecordedAt:       recordedAt,
	}, nil
}
