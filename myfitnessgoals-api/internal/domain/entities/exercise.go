package entities

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

type Exercise struct {
	Id          uuid.UUID
	Index       int
	Title       string
	Notes       string
	RestSeconds *int
	Sets        []Set

	RoutineId          *uuid.UUID
	WorkoutId          *uuid.UUID
	ExerciseTemplateId uuid.UUID
	ExerciseTemplate   ExerciseTemplate

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewExercise(
	index int,
	title string,
	notes string,
	restSeconds *int,
	routineId *uuid.UUID,
	workoutId *uuid.UUID,
	exerciseTemplateId uuid.UUID,
	sets []commands.CreateSetCommand, // <- new
) (*Exercise, error) {

	if err := isTitleValid(title); err != nil {
		return nil, err
	}

	if index < 0 {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "index_must_be_non_negative", map[string]interface{}{"index": index})
	}

	if (routineId == nil || *routineId == uuid.Nil) && (workoutId == nil || *workoutId == uuid.Nil) {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "routine_or_workout_id_required", map[string]interface{}{"field": "routineId/workoutId"})
	}

	if routineId != nil && *routineId != uuid.Nil && workoutId != nil && *workoutId != uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "only_one_of_routine_or_workout_id", map[string]interface{}{"routineId": routineId, "workoutId": workoutId})
	}

	if exerciseTemplateId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "exercise_template_id_required", map[string]interface{}{"field": "exerciseTemplateId"})
	}

	if err := validateRestSeconds(restSeconds); err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	// Validate set indexes are unique
	if err := validateUniqueSetIndexes(sets); err != nil {
		return nil, err
	}

	exercise := &Exercise{
		Id:                 uuid.New(),
		Index:              index,
		Title:              title,
		Notes:              notes,
		RestSeconds:        restSeconds,
		RoutineId:          routineId,
		WorkoutId:          workoutId,
		ExerciseTemplateId: exerciseTemplateId,
		CreatedAt:          now,
		UpdatedAt:          now,
		Sets:               make([]Set, 0, len(sets)), // initialize sets
	}

	// Create sets from commands
	for i := range sets {
		s := &sets[i]
		var prescriptionTargetType valueobjects.PrescriptionTargetType
		if s.PrescriptionTargetType != nil {
			prescriptionTargetType = valueobjects.PrescriptionTargetType(*s.PrescriptionTargetType)
		}

		set, err := NewSet(
			s.Index,
			valueobjects.SetType(s.Type),
			exercise.Id, // newly created exercise id
			s.LoadGrams,
			s.Reps,
			s.DistanceMillimeters,
			s.DurationSeconds,
			s.RPE,
			prescriptionTargetType,
			s.PrescribedWeightGrams,
			s.PrescribedMinReps,
			s.PrescribedMaxReps,
			s.PrescribedPercent1RM,
		)
		if err != nil {
			return nil, err
		}
		exercise.Sets = append(exercise.Sets, *set)
	}

	return exercise, nil
}

func (e *Exercise) Update(title *string) error {
	if title == nil || *title == "" {
		return errors.NewValidationError(errors.ErrRequiredField, "title_cannot_be_empty", map[string]interface{}{"field": "title"})
	}
	e.Title = *title
	e.UpdatedAt = time.Now().UTC()
	return nil
}

// ApplyUpdate mutates an existing exercise from a nested update command. It is
// the single chokepoint for nested exercise updates (routine/workout), so
// field invariants such as the rest period are enforced here and cannot be
// bypassed by individual callers.
func (e *Exercise) ApplyUpdate(cmd *commands.CreateExerciseCommand) error {
	if err := validateRestSeconds(cmd.RestSeconds); err != nil {
		return err
	}

	e.Index = cmd.Index
	e.Title = cmd.Title
	e.Notes = cmd.Notes
	e.RestSeconds = cmd.RestSeconds
	e.ExerciseTemplateId = cmd.ExerciseTemplateId
	e.UpdatedAt = time.Now().UTC()

	return e.UpdateSets(cmd.Sets)
}

// UpdateSets updates, creates, or soft-deletes sets based on the commands.
// Matching is by ID only — no index fallback.
func (e *Exercise) UpdateSets(setCommands []commands.CreateSetCommand) error {
	if err := validateUniqueSetIndexes(setCommands); err != nil {
		return err
	}

	// Build map of new sets by ID
	newSetsById := make(map[uuid.UUID]commands.CreateSetCommand)
	for i := range setCommands {
		if setCommands[i].Id != nil {
			newSetsById[*setCommands[i].Id] = setCommands[i]
		}
	}

	// Track existing sets by ID (only non-deleted)
	existingById := make(map[uuid.UUID]*Set)
	for i := range e.Sets {
		if e.Sets[i].DeletedAt == nil {
			existingById[e.Sets[i].Id] = &e.Sets[i]
		}
	}

	var updatedSets []Set
	matchedIds := make(map[uuid.UUID]bool)

	// Step 1: Process existing sets — match by ID only
	for setId, existingSet := range existingById {
		if newCmd, found := newSetsById[setId]; found {
			setType := valueobjects.SetType(newCmd.Type)

			var prescriptionTargetType *valueobjects.PrescriptionTargetType
			if newCmd.PrescriptionTargetType != nil {
				t := valueobjects.PrescriptionTargetType(*newCmd.PrescriptionTargetType)
				prescriptionTargetType = &t
			}

			if err := existingSet.Update(
				&newCmd.Index,
				&setType,
				nil,
				newCmd.LoadGrams,
				newCmd.Reps,
				newCmd.DistanceMillimeters,
				newCmd.DurationSeconds,
				newCmd.RPE,
				prescriptionTargetType,
				newCmd.PrescribedWeightGrams,
				newCmd.PrescribedMinReps,
				newCmd.PrescribedMaxReps,
				newCmd.PrescribedPercent1RM,
			); err != nil {
				return err
			}
			updatedSets = append(updatedSets, *existingSet)
			matchedIds[setId] = true
		} else {
			// Set not in request — soft delete
			existingSet.SoftDelete()
			updatedSets = append(updatedSets, *existingSet)
		}
	}

	// Step 2: Create new sets (commands with no ID or unmatched ID)
	for i := range setCommands {
		newCmd := &setCommands[i]
		if newCmd.Id != nil && matchedIds[*newCmd.Id] {
			continue
		}

		var prescriptionTargetType valueobjects.PrescriptionTargetType
		if newCmd.PrescriptionTargetType != nil {
			prescriptionTargetType = valueobjects.PrescriptionTargetType(*newCmd.PrescriptionTargetType)
		}

		set, err := NewSet(
			newCmd.Index,
			valueobjects.SetType(newCmd.Type),
			e.Id,
			newCmd.LoadGrams,
			newCmd.Reps,
			newCmd.DistanceMillimeters,
			newCmd.DurationSeconds,
			newCmd.RPE,
			prescriptionTargetType,
			newCmd.PrescribedWeightGrams,
			newCmd.PrescribedMinReps,
			newCmd.PrescribedMaxReps,
			newCmd.PrescribedPercent1RM,
		)
		if err != nil {
			return err
		}
		updatedSets = append(updatedSets, *set)
	}

	e.Sets = updatedSets
	e.UpdatedAt = time.Now().UTC()
	return nil
}

// FilterDeletedSets removes soft-deleted sets from the in-memory slice
func (e *Exercise) FilterDeletedSets() {
	active := make([]Set, 0, len(e.Sets))
	for i := range e.Sets {
		if e.Sets[i].DeletedAt == nil {
			active = append(active, e.Sets[i])
		}
	}
	e.Sets = active
}

// SoftDelete marks the exercise and all its sets as deleted
func (e *Exercise) SoftDelete() {
	now := time.Now().UTC()
	e.DeletedAt = &now

	// Cascade soft delete to sets
	for i := range e.Sets {
		e.Sets[i].SoftDelete()
	}
}

// validateRestSeconds rejects a negative rest period. Rest is optional, so a
// nil value is allowed; zero or greater is valid.
func validateRestSeconds(restSeconds *int) error {
	if restSeconds != nil && *restSeconds < 0 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "rest_seconds_must_be_non_negative", map[string]interface{}{"rest_seconds": *restSeconds})
	}
	return nil
}

func validateUniqueSetIndexes(cmds []commands.CreateSetCommand) error {
	if len(cmds) == 0 {
		return nil
	}

	// Collect all indexes
	indexes := make([]int, len(cmds))
	indexMap := make(map[int]bool)

	for i := range cmds {
		cmd := &cmds[i]
		// Check uniqueness
		if indexMap[cmd.Index] {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "set_index_must_be_unique", map[string]interface{}{"index": cmd.Index, "error": "duplicate"})
		}
		indexMap[cmd.Index] = true
		indexes[i] = cmd.Index
	}

	// Check sequential starting from 0
	for i := 0; i < len(indexes); i++ {
		if !indexMap[i] {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "set_indexes_must_be_sequential_from_zero", map[string]interface{}{"missing_index": i})
		}
	}

	return nil
}
