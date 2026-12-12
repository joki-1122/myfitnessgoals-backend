package valueobjects

import (
	"strings"

	"myfitnessgoals-api/internal/common/errors"
)

// PrescriptionTargetType discriminates how a Set's prescribed target is
// expressed. Empty means the set carries no prescription (today's default).
// percent_1rm stores only the percentage — the backend never resolves it to
// an actual weight; clients compute percent × their synced current one-rep-max
// locally, the same way personal records are shown without a network round
// trip.
type PrescriptionTargetType string

const (
	PrescriptionTargetNone        PrescriptionTargetType = ""
	PrescriptionTargetFixedWeight PrescriptionTargetType = "fixed_weight"
	PrescriptionTargetRepRange    PrescriptionTargetType = "rep_range"
	PrescriptionTargetPercent1RM  PrescriptionTargetType = "percent_1rm"
)

func NewPrescriptionTargetType(targetType string) (PrescriptionTargetType, error) {
	switch strings.ToLower(targetType) {
	case "":
		return PrescriptionTargetNone, nil
	case string(PrescriptionTargetFixedWeight):
		return PrescriptionTargetFixedWeight, nil
	case string(PrescriptionTargetRepRange):
		return PrescriptionTargetRepRange, nil
	case string(PrescriptionTargetPercent1RM):
		return PrescriptionTargetPercent1RM, nil
	default:
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_prescription_target_type", map[string]interface{}{
			"value": targetType,
		})
	}
}

// ValidatePrescriptionParams checks that the params provided match what this
// target type requires, and rejects params that don't belong to the type
// (e.g. a rep range on a fixed_weight target). weightGrams is validated
// against the same bounds as LoadInGrams. percent1RM is the percentage for a
// percent_1rm target (e.g. 80 for "80% of your one-rep-max") — the backend
// stores this raw and never resolves it to a weight.
func (t PrescriptionTargetType) ValidatePrescriptionParams(
	weightGrams, minReps, maxReps, percent1RM *int,
) error {
	unexpected := func(fields ...string) error {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "unexpected_prescription_target_fields", map[string]interface{}{
			"target_type":       string(t),
			"unexpected_fields": fields,
		})
	}
	missing := func(fields ...string) error {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "missing_required_prescription_target_fields", map[string]interface{}{
			"target_type":     string(t),
			"required_fields": fields,
		})
	}

	switch t {
	case PrescriptionTargetNone:
		if weightGrams != nil || minReps != nil || maxReps != nil || percent1RM != nil {
			return unexpected("prescription_target_type")
		}
	case PrescriptionTargetFixedWeight:
		if weightGrams == nil {
			return missing("prescribed_weight_in_grams")
		}
		if minReps != nil || maxReps != nil || percent1RM != nil {
			return unexpected("prescribed_min_reps", "prescribed_max_reps", "prescribed_percent_1rm")
		}
		if _, err := NewLoad(*weightGrams); err != nil {
			return err
		}
	case PrescriptionTargetRepRange:
		if minReps == nil || maxReps == nil {
			return missing("prescribed_min_reps", "prescribed_max_reps")
		}
		if weightGrams != nil || percent1RM != nil {
			return unexpected("prescribed_weight_in_grams", "prescribed_percent_1rm")
		}
		if *minReps < 0 {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "prescribed_min_reps_must_be_non_negative", map[string]interface{}{"prescribed_min_reps": *minReps})
		}
		if *maxReps < *minReps {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "prescribed_max_reps_must_be_gte_min", map[string]interface{}{"prescribed_min_reps": *minReps, "prescribed_max_reps": *maxReps})
		}
	case PrescriptionTargetPercent1RM:
		if percent1RM == nil {
			return missing("prescribed_percent_1rm")
		}
		if weightGrams != nil || minReps != nil || maxReps != nil {
			return unexpected("prescribed_weight_in_grams", "prescribed_min_reps", "prescribed_max_reps")
		}
		if *percent1RM <= 0 || *percent1RM > 500 {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "prescribed_percent_1rm_out_of_range", map[string]interface{}{"prescribed_percent_1rm": *percent1RM})
		}
	default:
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_prescription_target_type", map[string]interface{}{
			"value": string(t),
		})
	}

	return nil
}
