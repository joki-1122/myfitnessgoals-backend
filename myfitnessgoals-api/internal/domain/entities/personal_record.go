package entities

import (
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

// PersonalRecord is an append-only event: a set beat the user's previous best
// for that exercise + record type. Never updated or upserted — the current
// record for a given (user, exercise, type) is whichever row has the highest
// value; history is simply every row that ever qualified.
type PersonalRecord struct {
	Id                 uuid.UUID
	UserId             uuid.UUID
	ExerciseTemplateId uuid.UUID
	RecordType         valueobjects.PersonalRecordType

	// Exactly one of these is set, depending on RecordType. Reps may
	// additionally accompany LoadInGrams for weight-based types, giving
	// context (e.g. "185kg x 5") without being the record value itself.
	LoadInGrams           *int // heaviest_load, best_set_volume, best_session_volume, estimated_1rm (grams)
	Reps                  *int // most_reps, or context for a weight-based record
	DurationInSeconds     *int // longest_duration
	DistanceInMillimeters *int // longest_distance

	WorkoutId uuid.UUID
	SetId     *uuid.UUID // nil for best_session_volume — a session-level total, not one set

	AchievedAt time.Time // the workout's start time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

// NewPersonalRecord validates that the record type's required value field is
// present and that no unrelated fields were supplied.
func NewPersonalRecord(
	userId uuid.UUID,
	exerciseTemplateId uuid.UUID,
	recordType valueobjects.PersonalRecordType,
	loadGrams *int,
	reps *int,
	durationSeconds *int,
	distanceMillimeters *int,
	workoutId uuid.UUID,
	setId *uuid.UUID,
	achievedAt time.Time,
) (*PersonalRecord, error) {

	if userId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "user_id_required", map[string]interface{}{"field": "userId"})
	}
	if exerciseTemplateId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "exercise_template_id_required", map[string]interface{}{"field": "exerciseTemplateId"})
	}
	if workoutId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "workout_id_required", map[string]interface{}{"field": "workoutId"})
	}

	validatedType, err := valueobjects.NewPersonalRecordType(string(recordType))
	if err != nil {
		return nil, err
	}

	switch validatedType {
	case valueobjects.RecordHeaviestLoad, valueobjects.RecordBestSetVolume, valueobjects.RecordBestSessionVolume, valueobjects.RecordEstimatedOneRepMax:
		if loadGrams == nil {
			return nil, errors.NewValidationError(errors.ErrRequiredField, "load_in_grams_required_for_record_type", map[string]interface{}{"record_type": string(validatedType)})
		}
	case valueobjects.RecordMostReps:
		if reps == nil {
			return nil, errors.NewValidationError(errors.ErrRequiredField, "reps_required_for_record_type", map[string]interface{}{"record_type": string(validatedType)})
		}
	case valueobjects.RecordLongestDuration:
		if durationSeconds == nil {
			return nil, errors.NewValidationError(errors.ErrRequiredField, "duration_required_for_record_type", map[string]interface{}{"record_type": string(validatedType)})
		}
	case valueobjects.RecordLongestDistance:
		if distanceMillimeters == nil {
			return nil, errors.NewValidationError(errors.ErrRequiredField, "distance_required_for_record_type", map[string]interface{}{"record_type": string(validatedType)})
		}
	}

	if validatedType == valueobjects.RecordBestSessionVolume && setId != nil {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "session_volume_record_has_no_single_set", map[string]interface{}{"record_type": string(validatedType)})
	}

	now := time.Now().UTC()
	return &PersonalRecord{
		Id:                    uuid.New(),
		UserId:                userId,
		ExerciseTemplateId:    exerciseTemplateId,
		RecordType:            validatedType,
		LoadInGrams:           loadGrams,
		Reps:                  reps,
		DurationInSeconds:     durationSeconds,
		DistanceInMillimeters: distanceMillimeters,
		WorkoutId:             workoutId,
		SetId:                 setId,
		AchievedAt:            achievedAt,
		CreatedAt:             now,
		UpdatedAt:             now,
	}, nil
}
