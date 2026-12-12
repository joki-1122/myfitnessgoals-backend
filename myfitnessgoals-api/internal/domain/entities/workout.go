package entities

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"
	"time"

	"github.com/google/uuid"
)

type Workout struct {
	Id          uuid.UUID
	Title       string
	Description string
	UserId      uuid.UUID  // Owner user (client)
	RoutineId   *uuid.UUID // Source routine (nil if created standalone)
	StartTime   time.Time
	EndTime     time.Time

	Exercises []Exercise

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewWorkout(
	title string,
	description string,
	userId uuid.UUID,
	routineId *uuid.UUID,
	startTime, endTime time.Time,
	exerciseCommands []commands.CreateExerciseCommand,
) (*Workout, error) {

	if err := isTitleValid(title); err != nil {
		return nil, err
	}

	if err := isDescriptionValid(description); err != nil {
		return nil, err
	}

	if userId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "user_id_required", map[string]interface{}{"field": "userId"})
	}

	// Validate time range
	if endTime.Before(startTime) {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "end_time_before_start_time", map[string]interface{}{"start_time": startTime, "end_time": endTime})
	}

	// Validate maximum duration (8 hours)
	duration := endTime.Sub(startTime)
	if duration > 8*time.Hour {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "workout_duration_too_long", map[string]interface{}{"duration": duration.String(), "max_duration": "8h"})
	}

	// Validate exercise indexes are unique
	if err := validateUniqueExerciseIndexes(exerciseCommands); err != nil {
		return nil, err
	}

	workout := &Workout{
		Id:          uuid.New(),
		Title:       title,
		Description: description,
		UserId:      userId,
		RoutineId:   routineId,
		StartTime:   startTime,
		EndTime:     endTime,
		Exercises:   make([]Exercise, 0, len(exerciseCommands)),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	for _, cmd := range exerciseCommands {
		exercise, err := NewExercise(
			cmd.Index,              // int
			cmd.Title,              // string
			cmd.Notes,              // string
			cmd.RestSeconds,        // *int
			nil,                    // routineId (nil because it belongs to a workout)
			&workout.Id,            // workoutId (pointer to new workout)
			cmd.ExerciseTemplateId, // uuid.UUID
			cmd.Sets,               // []commands.CreateSetCommand
		)
		if err != nil {
			return nil, err
		}
		workout.Exercises = append(workout.Exercises, *exercise)
	}

	return workout, nil
}

func isTitleValid(title string) error {

	if title == "" || len(title) > 200 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "title_char_exceded", map[string]interface{}{"max_length": 200, "got": len(title)})
	}

	return nil
}

func (w *Workout) Update(title, description *string, startTime, endTime *time.Time, exerciseCommands []commands.CreateExerciseCommand) error {

	if title != nil {
		if err := isTitleValid(*title); err != nil {
			return err
		}
		w.Title = *title
	}

	if description != nil {
		if err := isDescriptionValid(*description); err != nil {
			return err
		}
		w.Description = *description
	}

	// If updating times, validate the range
	newStartTime := w.StartTime
	newEndTime := w.EndTime

	if startTime != nil {
		newStartTime = *startTime
		w.StartTime = *startTime
	}

	if endTime != nil {
		newEndTime = *endTime
		w.EndTime = *endTime
	}

	// Validate time range if either time was updated
	if startTime != nil || endTime != nil {
		if newEndTime.Before(newStartTime) {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "end_time_before_start_time", map[string]interface{}{"start_time": newStartTime, "end_time": newEndTime})
		}

		duration := newEndTime.Sub(newStartTime)
		if duration > 8*time.Hour {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "workout_duration_too_long", map[string]interface{}{"duration": duration.String(), "max_duration": "8h"})
		}
	}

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
		for i := range w.Exercises {
			if w.Exercises[i].DeletedAt == nil {
				existingById[w.Exercises[i].Id] = &w.Exercises[i]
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
				nil,
				&w.Id,
				newCmd.ExerciseTemplateId,
				newCmd.Sets,
			)
			if err != nil {
				return err
			}
			updatedExercises = append(updatedExercises, *exercise)
		}

		w.Exercises = updatedExercises
	}

	w.UpdatedAt = time.Now().UTC()

	return nil
}

// FilterDeleted removes soft-deleted exercises and their sets from the in-memory slice
func (w *Workout) FilterDeleted() {
	active := make([]Exercise, 0, len(w.Exercises))
	for i := range w.Exercises {
		if w.Exercises[i].DeletedAt == nil {
			w.Exercises[i].FilterDeletedSets()
			active = append(active, w.Exercises[i])
		}
	}
	w.Exercises = active
}

// SoftDelete marks the workout and all its exercises as deleted
func (w *Workout) SoftDelete() {
	now := time.Now().UTC()
	w.DeletedAt = &now

	// Cascade soft delete to exercises
	for i := range w.Exercises {
		w.Exercises[i].SoftDelete()
	}
}
