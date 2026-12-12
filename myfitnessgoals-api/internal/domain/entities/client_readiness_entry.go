package entities

import (
	"time"

	"github.com/google/uuid"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

type ClientReadinessEntry struct {
	ID            uuid.UUID
	ClientID      uuid.UUID
	RecordedBy    uuid.UUID
	SleepQuality  int
	SorenessLevel int
	StressLevel   int
	EnergyLevel   int
	Notes         string
	RecordedAt    time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func NewClientReadinessEntry(
	clientID uuid.UUID,
	recordedBy uuid.UUID,
	sleepQuality int,
	sorenessLevel int,
	stressLevel int,
	energyLevel int,
	notes string,
	recordedAt time.Time,
) (*ClientReadinessEntry, error) {
	if clientID == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "client_id_required", map[string]interface{}{"field": "client_id"})
	}
	if recordedBy == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "user_id_required", map[string]interface{}{"field": "user_id"})
	}

	if !isReadinessScoreValid(sleepQuality) || !isReadinessScoreValid(sorenessLevel) || !isReadinessScoreValid(stressLevel) || !isReadinessScoreValid(energyLevel) {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_readiness_score", map[string]interface{}{
			"sleep_quality":  sleepQuality,
			"soreness_level": sorenessLevel,
			"stress_level":   stressLevel,
			"energy_level":   energyLevel,
		})
	}

	if recordedAt.IsZero() {
		recordedAt = time.Now().UTC()
	}

	now := time.Now().UTC()
	return &ClientReadinessEntry{
		ID:            uuid.New(),
		ClientID:      clientID,
		RecordedBy:    recordedBy,
		SleepQuality:  sleepQuality,
		SorenessLevel: sorenessLevel,
		StressLevel:   stressLevel,
		EnergyLevel:   energyLevel,
		Notes:         notes,
		RecordedAt:    recordedAt.UTC(),
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func isReadinessScoreValid(score int) bool {
	return score >= 1 && score <= 5
}
