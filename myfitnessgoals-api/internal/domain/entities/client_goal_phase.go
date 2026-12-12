package entities

import (
	"strings"
	"time"

	"github.com/google/uuid"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

const (
	GoalPhaseFatLoss      = "fat_loss"
	GoalPhaseHypertrophy  = "hypertrophy"
	GoalPhaseStrength     = "strength"
	GoalPhaseConditioning = "conditioning"
)

type ClientGoalPhase struct {
	ID        uuid.UUID
	ClientID  uuid.UUID
	CreatedBy uuid.UUID
	Phase     string
	StartDate time.Time
	EndDate   *time.Time
	Notes     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewClientGoalPhase(
	clientID uuid.UUID,
	createdBy uuid.UUID,
	phase string,
	startDate time.Time,
	endDate *time.Time,
	notes string,
) (*ClientGoalPhase, error) {
	if clientID == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "client_id_required", map[string]interface{}{"field": "client_id"})
	}
	if createdBy == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "user_id_required", map[string]interface{}{"field": "user_id"})
	}

	normalized := strings.ToLower(strings.TrimSpace(phase))
	switch normalized {
	case GoalPhaseFatLoss, GoalPhaseHypertrophy, GoalPhaseStrength, GoalPhaseConditioning:
	default:
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_goal_phase", map[string]interface{}{"phase": phase})
	}

	if startDate.IsZero() {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "goal_phase_start_required", map[string]interface{}{"field": "start_date"})
	}

	startDate = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.UTC)
	if endDate != nil {
		normalizedEnd := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, time.UTC)
		if normalizedEnd.Before(startDate) {
			return nil, apperrors.NewValidationError(apperrors.ErrStartDateAfterEnd, "goal_phase_end_before_start", nil)
		}
		endDate = &normalizedEnd
	}

	now := time.Now().UTC()
	return &ClientGoalPhase{
		ID:        uuid.New(),
		ClientID:  clientID,
		CreatedBy: createdBy,
		Phase:     normalized,
		StartDate: startDate,
		EndDate:   endDate,
		Notes:     notes,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
