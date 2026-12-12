package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
	"strings"
)

type ExerciseModality string

const (
	ModalityWeightAndReps       ExerciseModality = "weight_and_reps"
	ModalityBodyweightReps      ExerciseModality = "bodyweight_reps"
	ModalityWeightedBodyweight  ExerciseModality = "weighted_bodyweight"
	ModalityAssistedBodyweight  ExerciseModality = "assisted_bodyweight"
	ModalityDuration            ExerciseModality = "duration"
	ModalityDurationAndWeight   ExerciseModality = "duration_and_weight"
	ModalityDistanceAndDuration ExerciseModality = "distance_and_duration"
	ModalityWeightAndDistance   ExerciseModality = "weight_and_distance"
)

func NewExerciseModality(s string) (ExerciseModality, error) {
	switch ExerciseModality(strings.ToLower(s)) {
	case ModalityWeightAndReps,
		ModalityBodyweightReps,
		ModalityWeightedBodyweight,
		ModalityAssistedBodyweight,
		ModalityDuration,
		ModalityDurationAndWeight,
		ModalityDistanceAndDuration,
		ModalityWeightAndDistance:
		return ExerciseModality(strings.ToLower(s)), nil
	default:
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_exercise_modality", map[string]interface{}{
			"value": s,
		})
	}
}

// ValidateSetFields checks that the fields provided match what this modality requires.
func (m ExerciseModality) ValidateSetFields(load, reps, distance, duration *int) error {
	missing := func(fields ...string) error {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "missing_required_set_fields", map[string]interface{}{
			"modality":        string(m),
			"required_fields": fields,
		})
	}

	switch m {
	case ModalityWeightAndReps, ModalityWeightedBodyweight, ModalityAssistedBodyweight:
		if reps == nil || load == nil {
			return missing("reps", "load_in_grams")
		}
	case ModalityBodyweightReps:
		if reps == nil {
			return missing("reps")
		}
	case ModalityDuration:
		if duration == nil {
			return missing("duration_in_seconds")
		}
	case ModalityDurationAndWeight:
		if duration == nil || load == nil {
			return missing("duration_in_seconds", "load_in_grams")
		}
	case ModalityDistanceAndDuration:
		if distance == nil || duration == nil {
			return missing("distance_in_millimeters", "duration_in_seconds")
		}
	case ModalityWeightAndDistance:
		if load == nil || distance == nil {
			return missing("load_in_grams", "distance_in_millimeters")
		}
	default:
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_exercise_modality", map[string]interface{}{
			"value": string(m),
		})
	}

	return nil
}

// ApplicableRecordTypes lists which PersonalRecordType values make sense for
// this modality. "most_reps" is deliberately excluded for every modality with
// a weight component — reps at different weights aren't comparable, so a
// global "most reps ever" would be misleading for anything but bodyweight-only
// work, where reps genuinely is the metric.
func (m ExerciseModality) ApplicableRecordTypes() []PersonalRecordType {
	switch m {
	case ModalityWeightAndReps, ModalityWeightedBodyweight:
		return []PersonalRecordType{RecordHeaviestLoad, RecordBestSetVolume, RecordBestSessionVolume, RecordEstimatedOneRepMax}
	case ModalityAssistedBodyweight:
		// Deliberately none of the load/volume/1RM types: for assisted exercises,
		// the stored "load" is assistance weight, where LESS is the improvement
		// (more of your own bodyweight, unassisted). Detection (beats()) always
		// treats a higher stored value as better, so applying those record types
		// here would silently record backwards results — a decrease in assistance
		// (a real gain) would never register, while an increase (a regression)
		// would wrongly show as a new "heaviest load" PR.
		return nil
	case ModalityBodyweightReps:
		return []PersonalRecordType{RecordMostReps}
	case ModalityDuration:
		return []PersonalRecordType{RecordLongestDuration}
	case ModalityDurationAndWeight:
		return []PersonalRecordType{RecordHeaviestLoad, RecordLongestDuration}
	case ModalityDistanceAndDuration:
		return []PersonalRecordType{RecordLongestDistance, RecordLongestDuration}
	case ModalityWeightAndDistance:
		return []PersonalRecordType{RecordHeaviestLoad, RecordLongestDistance}
	default:
		return nil
	}
}
