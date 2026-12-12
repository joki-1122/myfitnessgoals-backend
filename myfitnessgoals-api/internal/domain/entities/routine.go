package entities

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"
	"time"

	"github.com/google/uuid"
)

type Routine struct {
	Id        uuid.UUID
	Title     string
	UserId    *uuid.UUID // Owner user (client who will use this routine) - nullable until assigned
	CreatedBy uuid.UUID  // Trainer who created this routine
	ProgramId *uuid.UUID // Set when this routine is a private program-member copy; nil for standalone routines
	Exercises []Exercise

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewRoutine(
	title string,
	userId *uuid.UUID,
	createdBy uuid.UUID,
	exerciseCommands []commands.CreateExerciseCommand,
) (*Routine, error) {

	if err := isTitleValid(title); err != nil {
		return nil, err
	}

	// userId is optional - can be assigned later
	if userId != nil && *userId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "user_id_invalid", map[string]interface{}{"field": "userId"})
	}

	if createdBy == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "created_by_required", map[string]interface{}{"field": "createdBy"})
	}

	// Validate exercise indexes are unique
	if err := validateUniqueExerciseIndexes(exerciseCommands); err != nil {
		return nil, err
	}

	routine := &Routine{
		Id:        uuid.New(),
		Title:     title,
		UserId:    userId,
		CreatedBy: createdBy,
		Exercises: make([]Exercise, 0, len(exerciseCommands)),

		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	for _, cmd := range exerciseCommands {
		exercise, err := NewExercise(
			cmd.Index,              // int
			cmd.Title,              // string
			cmd.Notes,              // string
			cmd.RestSeconds,        // *int
			&routine.Id,            // routineId
			nil,                    // workoutId
			cmd.ExerciseTemplateId, // uuid.UUID
			cmd.Sets,               // []commands.CreateSetCommand
		)
		if err != nil {
			return nil, err
		}
		routine.Exercises = append(routine.Exercises, *exercise)
	}

	return routine, nil
}

func (e *Routine) Update(title string, exerciseCommands []commands.CreateExerciseCommand) error {

	if title == "" {
		return errors.NewValidationError(errors.ErrRequiredField, "title_cannot_be_empty", map[string]interface{}{"field": "title"})
	}

	e.Title = title

	// Only update exercises if provided
	if len(exerciseCommands) > 0 {
		// Validate exercise indexes are unique
		if err := validateUniqueExerciseIndexes(exerciseCommands); err != nil {
			return err
		}

		// Build map of new exercises by ID for lookup
		newExercisesById := make(map[uuid.UUID]commands.CreateExerciseCommand)
		for _, cmd := range exerciseCommands {
			if cmd.Id != nil {
				newExercisesById[*cmd.Id] = cmd
			}
		}

		// Track existing exercises by ID (only non-deleted)
		existingById := make(map[uuid.UUID]*Exercise)
		for i := range e.Exercises {
			if e.Exercises[i].DeletedAt == nil {
				existingById[e.Exercises[i].Id] = &e.Exercises[i]
			}
		}

		var updatedExercises []Exercise
		matchedIds := make(map[uuid.UUID]bool)

		// Step 1: Process existing exercises — match by ID only
		for exerciseId, existingExercise := range existingById {
			if newCmd, found := newExercisesById[exerciseId]; found {
				// Exercise still exists — update it through the chokepoint
				if err := existingExercise.ApplyUpdate(&newCmd); err != nil {
					return err
				}

				updatedExercises = append(updatedExercises, *existingExercise)
				matchedIds[exerciseId] = true
			} else {
				// Exercise not in request — soft delete
				existingExercise.SoftDelete()
				updatedExercises = append(updatedExercises, *existingExercise)
			}
		}

		// Step 2: Create new exercises (commands with no ID or unmatched ID)
		for _, newCmd := range exerciseCommands {
			if newCmd.Id != nil && matchedIds[*newCmd.Id] {
				continue
			}

			exercise, err := NewExercise(
				newCmd.Index,
				newCmd.Title,
				newCmd.Notes,
				newCmd.RestSeconds,
				&e.Id,
				nil,
				newCmd.ExerciseTemplateId,
				newCmd.Sets,
			)
			if err != nil {
				return err
			}
			updatedExercises = append(updatedExercises, *exercise)
		}

		e.Exercises = updatedExercises
	}

	e.UpdatedAt = time.Now().UTC()

	return nil
}

// IsProgramMember reports whether this routine is a private copy created as
// part of a program assignment (ProgramService.AssignToClient), as opposed to
// a standalone routine. Program-member copies are excluded from the client's
// standalone "My Routines" list (GetPaginated) but ARE included in routine
// sync — this is the canonical check for that distinction; queries that need
// it should mirror this definition (ProgramId != nil) rather than re-deriving it.
func (r *Routine) IsProgramMember() bool {
	return r.ProgramId != nil
}

// FilterDeleted removes soft-deleted exercises and their sets from the in-memory slice
func (r *Routine) FilterDeleted() {
	active := make([]Exercise, 0, len(r.Exercises))
	for i := range r.Exercises {
		if r.Exercises[i].DeletedAt == nil {
			r.Exercises[i].FilterDeletedSets()
			active = append(active, r.Exercises[i])
		}
	}
	r.Exercises = active
}

// SoftDelete marks the routine and all its exercises as deleted
func (r *Routine) SoftDelete() {
	now := time.Now().UTC()
	r.DeletedAt = &now

	// Cascade soft delete to exercises
	for i := range r.Exercises {
		r.Exercises[i].SoftDelete()
	}
}

func validateUniqueExerciseIndexes(cmds []commands.CreateExerciseCommand) error {
	if len(cmds) == 0 {
		return nil
	}

	// Collect all indexes
	indexes := make([]int, len(cmds))
	indexMap := make(map[int]bool)

	for i, cmd := range cmds {
		// Check uniqueness
		if indexMap[cmd.Index] {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "exercise_index_must_be_unique", map[string]interface{}{"index": cmd.Index, "error": "duplicate"})
		}
		indexMap[cmd.Index] = true
		indexes[i] = cmd.Index
	}

	// Check sequential starting from 0
	for i := 0; i < len(indexes); i++ {
		if !indexMap[i] {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "exercise_indexes_must_be_sequential_from_zero", map[string]interface{}{"missing_index": i})
		}
	}

	return nil
}
