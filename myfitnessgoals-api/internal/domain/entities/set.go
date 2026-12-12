package entities

import (
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

type Set struct {
	Id                    uuid.UUID
	Index                 int
	Type                  valueobjects.SetType
	ExerciseId            uuid.UUID
	LoadInGrams           *valueobjects.LoadInGrams
	Reps                  *int
	DistanceInMillimeters *valueobjects.DistanceInMillimeters
	DurationInSeconds     *int
	RPE                   *valueobjects.RPE

	PrescriptionTargetType  valueobjects.PrescriptionTargetType
	PrescribedWeightInGrams *valueobjects.LoadInGrams
	PrescribedMinReps       *int
	PrescribedMaxReps       *int
	PrescribedPercent1RM    *int

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewSet(
	index int,
	setType valueobjects.SetType,
	exerciseId uuid.UUID,
	loadGrams *int,
	reps *int,
	distanceMillimeters *int,
	durationSeconds *int,
	rpe *int,
	prescriptionTargetType valueobjects.PrescriptionTargetType,
	prescribedWeightGrams *int,
	prescribedMinReps *int,
	prescribedMaxReps *int,
	prescribedPercent1RM *int,
) (*Set, error) {

	if index < 0 {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "index_must_be_non_negative", map[string]interface{}{"index": index})
	}

	if exerciseId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "exercise_id_required", map[string]interface{}{"field": "exerciseId"})
	}

	// A set must always have a valid type, regardless of which path created it
	// (direct /sets/create, or nested inside an exercise/routine/workout). Validate
	// and normalize here so the invariant holds for every client and code path.
	validatedType, err := valueobjects.NewSetType(string(setType))
	if err != nil {
		return nil, err
	}
	setType = validatedType

	// Reps must be non-negative when provided, mirroring Set.Update so the
	// create and update paths enforce the same invariant.
	if reps != nil && *reps < 0 {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "reps_must_be_non_negative", map[string]interface{}{"reps": *reps})
	}

	// Duration must be non-negative when provided.
	if durationSeconds != nil && *durationSeconds < 0 {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "duration_must_be_non_negative", map[string]interface{}{"duration_seconds": *durationSeconds})
	}

	// Validate LoadInGrams if present
	var loadVO *valueobjects.LoadInGrams
	if loadGrams != nil {
		load, err := valueobjects.NewLoad(*loadGrams)
		if err != nil {
			return nil, err
		}
		loadVO = &load
	}

	// Validate DistanceInMillimeters if present
	var distVO *valueobjects.DistanceInMillimeters
	if distanceMillimeters != nil {
		dist, err := valueobjects.NewDistance(*distanceMillimeters)
		if err != nil {
			return nil, err
		}
		distVO = &dist
	}

	// Validate RPE if present
	var rpeVO *valueobjects.RPE
	if rpe != nil {
		r, err := valueobjects.NewRPE(*rpe)
		if err != nil {
			return nil, err
		}
		rpeVO = &r
	}

	// A prescription target must always be validated here too, regardless of
	// which path created it, mirroring the SetType invariant above (#304).
	validatedTargetType, err := valueobjects.NewPrescriptionTargetType(string(prescriptionTargetType))
	if err != nil {
		return nil, err
	}
	if err := validatedTargetType.ValidatePrescriptionParams(
		prescribedWeightGrams, prescribedMinReps, prescribedMaxReps, prescribedPercent1RM,
	); err != nil {
		return nil, err
	}

	var prescribedWeightVO *valueobjects.LoadInGrams
	if prescribedWeightGrams != nil {
		w, err := valueobjects.NewLoad(*prescribedWeightGrams)
		if err != nil {
			return nil, err
		}
		prescribedWeightVO = &w
	}

	now := time.Now().UTC()
	return &Set{
		Id:                    uuid.New(),
		Index:                 index,
		Type:                  setType,
		ExerciseId:            exerciseId,
		LoadInGrams:           loadVO,
		Reps:                  reps,
		DistanceInMillimeters: distVO,
		DurationInSeconds:     durationSeconds,
		RPE:                   rpeVO,

		PrescriptionTargetType:  validatedTargetType,
		PrescribedWeightInGrams: prescribedWeightVO,
		PrescribedMinReps:       prescribedMinReps,
		PrescribedMaxReps:       prescribedMaxReps,
		PrescribedPercent1RM:    prescribedPercent1RM,

		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// hasAnyPrescriptionField reports whether any prescription sub-field was
// provided, used to detect an update that supplies prescription details
// without the discriminating target type.
func hasAnyPrescriptionField(
	prescribedWeightGrams, prescribedMinReps, prescribedMaxReps, prescribedPercent1RM *int,
) bool {
	return prescribedWeightGrams != nil ||
		prescribedMinReps != nil ||
		prescribedMaxReps != nil ||
		prescribedPercent1RM != nil
}

func (s *Set) UpdateLoad(loadGrams int) error {
	load, err := valueobjects.NewLoad(loadGrams)
	if err != nil {
		return err
	}
	s.LoadInGrams = &load
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *Set) UpdateReps(reps int) error {
	if reps < 0 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "reps_must_be_non_negative", map[string]interface{}{"reps": reps})
	}
	s.Reps = &reps
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *Set) IsDeleted() bool {
	return s.DeletedAt != nil
}

func (s *Set) Update(
	index *int,
	setType *valueobjects.SetType,
	exerciseId *uuid.UUID,
	loadGrams *int,
	reps *int,
	distanceMillimeters *int,
	durationSeconds *int,
	rpe *int,
	prescriptionTargetType *valueobjects.PrescriptionTargetType,
	prescribedWeightGrams *int,
	prescribedMinReps *int,
	prescribedMaxReps *int,
	prescribedPercent1RM *int,
) error {

	// Optional updates
	if index != nil {
		if *index < 0 {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "index_must_be_non_negative", map[string]interface{}{"index": *index})
		}
		s.Index = *index
	}

	// An empty type means "leave unchanged" (partial-patch semantics). Any
	// provided type must be valid; this closes the bypass where a raw,
	// unvalidated SetType could be set via Exercise.UpdateSets.
	if setType != nil && *setType != "" {
		validatedType, err := valueobjects.NewSetType(string(*setType))
		if err != nil {
			return err
		}
		s.Type = validatedType
	}

	if exerciseId != nil && *exerciseId != uuid.Nil {
		s.ExerciseId = *exerciseId
	}

	if loadGrams != nil {
		load, err := valueobjects.NewLoad(*loadGrams)
		if err != nil {
			return err
		}
		s.LoadInGrams = &load
	}

	if reps != nil {
		if *reps < 0 {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "reps_must_be_non_negative", map[string]interface{}{"reps": *reps})
		}
		s.Reps = reps
	}

	if distanceMillimeters != nil {
		dist, err := valueobjects.NewDistance(*distanceMillimeters)
		if err != nil {
			return err
		}
		s.DistanceInMillimeters = &dist
	}

	if durationSeconds != nil {
		if *durationSeconds < 0 {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "duration_must_be_non_negative", map[string]interface{}{"duration_seconds": *durationSeconds})
		}
		s.DurationInSeconds = durationSeconds
	}

	if rpe != nil {
		r, err := valueobjects.NewRPE(*rpe)
		if err != nil {
			return err
		}
		s.RPE = &r
	}

	// A nil prescriptionTargetType means "leave the prescription unchanged"
	// (partial-patch semantics). Unlike SetType, an explicitly-provided empty
	// value is meaningful here — it clears an existing prescription — so the
	// pointer itself (not its contents) is the presence signal. Because of that,
	// a caller who sends a prescription sub-field (e.g. just a new weight) but
	// omits prescriptionTargetType would otherwise have the whole update silently
	// discarded; reject that combination explicitly instead of no-oping it.
	if prescriptionTargetType == nil && hasAnyPrescriptionField(
		prescribedWeightGrams, prescribedMinReps, prescribedMaxReps, prescribedPercent1RM,
	) {
		return errors.NewValidationError(errors.ErrRequiredField, "prescription_target_type_required_with_prescription_fields", nil)
	}

	if prescriptionTargetType != nil {
		validatedTargetType, err := valueobjects.NewPrescriptionTargetType(string(*prescriptionTargetType))
		if err != nil {
			return err
		}
		if err := validatedTargetType.ValidatePrescriptionParams(
			prescribedWeightGrams, prescribedMinReps, prescribedMaxReps, prescribedPercent1RM,
		); err != nil {
			return err
		}

		var prescribedWeightVO *valueobjects.LoadInGrams
		if prescribedWeightGrams != nil {
			w, err := valueobjects.NewLoad(*prescribedWeightGrams)
			if err != nil {
				return err
			}
			prescribedWeightVO = &w
		}

		s.PrescriptionTargetType = validatedTargetType
		s.PrescribedWeightInGrams = prescribedWeightVO
		s.PrescribedMinReps = prescribedMinReps
		s.PrescribedMaxReps = prescribedMaxReps
		s.PrescribedPercent1RM = prescribedPercent1RM
	}

	s.UpdatedAt = time.Now().UTC()
	return nil
}

// SoftDelete marks the set as deleted
func (s *Set) SoftDelete() {
	now := time.Now().UTC()
	s.DeletedAt = &now
}
