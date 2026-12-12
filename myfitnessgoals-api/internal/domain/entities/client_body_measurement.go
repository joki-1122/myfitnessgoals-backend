package entities

import (
	"time"

	"github.com/google/uuid"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

type ClientBodyMeasurement struct {
	ID               uuid.UUID
	ClientID         uuid.UUID
	RecordedBy       uuid.UUID
	RecordedAt       time.Time
	WeightInGrams    *int
	WaistMillimeters *int
	HipMillimeters   *int
	BodyFatPercent   *float64
	Notes            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

func NewClientBodyMeasurement(
	clientID uuid.UUID,
	recordedBy uuid.UUID,
	recordedAt time.Time,
	weightInGrams *int,
	waistMillimeters *int,
	hipMillimeters *int,
	bodyFatPercent *float64,
	notes string,
) (*ClientBodyMeasurement, error) {
	if clientID == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "client_id_required", map[string]interface{}{"field": "client_id"})
	}
	if recordedBy == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "user_id_required", map[string]interface{}{"field": "user_id"})
	}

	if weightInGrams != nil && (*weightInGrams < 30000 || *weightInGrams > 300000) {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidWeight, "weight_validation", map[string]interface{}{"field": "weight_in_grams"})
	}
	if waistMillimeters != nil && (*waistMillimeters < 300 || *waistMillimeters > 3000) {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_waist_measurement", map[string]interface{}{"field": "waist_millimeters"})
	}
	if hipMillimeters != nil && (*hipMillimeters < 300 || *hipMillimeters > 3000) {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_hip_measurement", map[string]interface{}{"field": "hip_millimeters"})
	}
	if bodyFatPercent != nil && (*bodyFatPercent < 0 || *bodyFatPercent > 80) {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_body_fat_percent", map[string]interface{}{"field": "body_fat_percent"})
	}

	if recordedAt.IsZero() {
		recordedAt = time.Now().UTC()
	}

	now := time.Now().UTC()
	return &ClientBodyMeasurement{
		ID:               uuid.New(),
		ClientID:         clientID,
		RecordedBy:       recordedBy,
		RecordedAt:       recordedAt.UTC(),
		WeightInGrams:    weightInGrams,
		WaistMillimeters: waistMillimeters,
		HipMillimeters:   hipMillimeters,
		BodyFatPercent:   bodyFatPercent,
		Notes:            notes,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}
