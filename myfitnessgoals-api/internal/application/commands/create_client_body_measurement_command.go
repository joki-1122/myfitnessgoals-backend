package commands

import (
	"time"

	"github.com/google/uuid"
)

type CreateClientBodyMeasurementCommand struct {
	ClientID         uuid.UUID
	WeightInGrams    *int
	WaistMillimeters *int
	HipMillimeters   *int
	BodyFatPercent   *float64
	Notes            string
	RecordedAt       time.Time
}
