package valueobjects

import (
	"strings"

	"myfitnessgoals-api/internal/common/errors"
)

// PersonalRecordType is which kind of best-ever value a PersonalRecord tracks.
// Which types apply to a given set is determined by its exercise's modality —
// see ExerciseModality.ApplicableRecordTypes.
type PersonalRecordType string

const (
	RecordHeaviestLoad       PersonalRecordType = "heaviest_load"
	RecordBestSetVolume      PersonalRecordType = "best_set_volume"
	RecordBestSessionVolume  PersonalRecordType = "best_session_volume"
	RecordEstimatedOneRepMax PersonalRecordType = "estimated_1rm"
	RecordMostReps           PersonalRecordType = "most_reps"
	RecordLongestDuration    PersonalRecordType = "longest_duration"
	RecordLongestDistance    PersonalRecordType = "longest_distance"
)

func NewPersonalRecordType(s string) (PersonalRecordType, error) {
	switch PersonalRecordType(strings.ToLower(s)) {
	case RecordHeaviestLoad, RecordBestSetVolume, RecordBestSessionVolume, RecordEstimatedOneRepMax,
		RecordMostReps, RecordLongestDuration, RecordLongestDistance:
		return PersonalRecordType(strings.ToLower(s)), nil
	default:
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_personal_record_type", map[string]interface{}{
			"value": s,
		})
	}
}
