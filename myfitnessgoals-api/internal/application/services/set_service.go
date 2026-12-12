package services

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/converters"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SetService struct {
	setRepo         repositories.SetRepository
	exerciseRepo    repositories.ExerciseRepository
	workoutRepo     repositories.WorkoutRepository
	routineRepo     repositories.RoutineRepository
	contractRepo    repositories.TrainingContractRepository
	notificationSvc interfaces.NotificationService
	current         interfaces.CurrentUserService
	logger          logging.UnifiedLogger
	planQueuer      planChangeQueuer
}

// WithPlanNotifier enables the debounced "your coach updated your plan" push
// when a coach changes a client's plan. Optional: without it only silent syncs
// are sent.
func (s *SetService) WithPlanNotifier(queuer planChangeQueuer) *SetService {
	s.planQueuer = queuer
	return s
}

func NewSetService(
	setRepo repositories.SetRepository,
	exerciseRepo repositories.ExerciseRepository,
	workoutRepo repositories.WorkoutRepository,
	routineRepo repositories.RoutineRepository,
	contractRepo repositories.TrainingContractRepository,
	notificationService interfaces.NotificationService,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *SetService {
	return &SetService{
		setRepo:         setRepo,
		exerciseRepo:    exerciseRepo,
		workoutRepo:     workoutRepo,
		routineRepo:     routineRepo,
		contractRepo:    contractRepo,
		notificationSvc: notificationService,
		current:         current,
		logger:          logger,
	}
}

func (s *SetService) Create(
	ctx context.Context,
	command *commands.CreateSetCommand,
) (*dtos.SetDto, error) {

	s.logger.InfoContext(ctx, "Creating set",
		zap.Int("index", command.Index),
		zap.String("type", command.Type))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, command.ExerciseId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise for modality validation", zap.Error(err))
		return nil, err
	}

	subjectUserId, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true)
	if err != nil {
		return nil, err
	}

	if err = exercise.ExerciseTemplate.Modality.ValidateSetFields(
		command.LoadGrams,
		command.Reps,
		command.DistanceMillimeters,
		command.DurationSeconds,
	); err != nil {
		s.logger.ErrorContext(ctx, "Set fields do not match exercise modality", zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	setType, err := valueobjects.NewSetType(command.Type)
	if err != nil {
		return nil, TranslateError(ctx, err)
	}

	var prescriptionTargetType valueobjects.PrescriptionTargetType
	if command.PrescriptionTargetType != nil {
		prescriptionTargetType = valueobjects.PrescriptionTargetType(*command.PrescriptionTargetType)
	}

	set, err := entities.NewSet(
		command.Index,
		setType,
		command.ExerciseId,
		command.LoadGrams,
		command.Reps,
		command.DistanceMillimeters,
		command.DurationSeconds,
		command.RPE,
		prescriptionTargetType,
		command.PrescribedWeightGrams,
		command.PrescribedMinReps,
		command.PrescribedMaxReps,
		command.PrescribedPercent1RM,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create set entity", zap.Error(err))
		return nil, err
	}

	if err = s.setRepo.CreateSet(ctx, set); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save set",
			zap.String("set_id", set.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncSets)
	notifyClientOfRoutineEdit(ctx, s.notificationSvc, s.planQueuer, user.Id, exercise, subjectUserId, SyncSets)

	s.logger.InfoContext(ctx, "Set created successfully",
		zap.String("set_id", set.Id.String()))

	return dtos.ToSetDto(set), nil
}

func (s *SetService) Get(ctx context.Context, id uuid.UUID) (*dtos.SetDto, error) {
	s.logger.InfoContext(ctx, "Fetching set", zap.String("set_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	set, err := s.setRepo.GetSet(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch set",
			zap.String("set_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, set.ExerciseId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch parent exercise for set ownership check",
			zap.String("exercise_id", set.ExerciseId.String()),
			zap.Error(err))
		return nil, err
	}

	if _, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, false); err != nil {
		return nil, err
	}

	return dtos.ToSetDto(set), nil
}

func (s *SetService) Update(
	ctx context.Context,
	cmd *commands.UpdateSetCommand,
) (*dtos.SetDto, error) {

	s.logger.InfoContext(ctx, "Updating set", zap.String("set_id", cmd.Id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	// Fetch the existing set
	set, err := s.setRepo.GetSet(ctx, cmd.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch set for update",
			zap.String("set_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, set.ExerciseId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise for modality validation", zap.Error(err))
		return nil, err
	}

	subjectUserId, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true)
	if err != nil {
		return nil, err
	}

	// Merge existing set state with command overrides before validating modality.
	// Update is a partial patch — only fields present in cmd override the existing values.
	resolvedLoad := converters.ConvertToIntPointer(set.LoadInGrams)
	if cmd.LoadGrams != nil {
		resolvedLoad = cmd.LoadGrams
	}
	resolvedReps := set.Reps
	if cmd.Reps != nil {
		resolvedReps = cmd.Reps
	}
	resolvedDistance := converters.ConvertToIntPointer(set.DistanceInMillimeters)
	if cmd.DistanceMillimeters != nil {
		resolvedDistance = cmd.DistanceMillimeters
	}
	resolvedDuration := set.DurationInSeconds
	if cmd.DurationSeconds != nil {
		resolvedDuration = cmd.DurationSeconds
	}

	if err = exercise.ExerciseTemplate.Modality.ValidateSetFields(
		resolvedLoad,
		resolvedReps,
		resolvedDistance,
		resolvedDuration,
	); err != nil {
		s.logger.ErrorContext(ctx, "Set fields do not match exercise modality", zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	// Convert command fields to pointers for partial update
	var indexPtr *int
	if cmd.Index >= 0 {
		indexPtr = &cmd.Index
	}

	var setTypePtr *valueobjects.SetType
	if cmd.Type != "" {
		t, err := valueobjects.NewSetType(cmd.Type)
		if err != nil {
			return nil, TranslateError(ctx, err)
		}
		setTypePtr = &t
	}

	var exerciseIdPtr *uuid.UUID
	if cmd.ExerciseId != uuid.Nil {
		exerciseIdPtr = &cmd.ExerciseId
		// If moving the set to a different exercise, verify ownership of the target exercise too
		if cmd.ExerciseId != set.ExerciseId {
			targetExercise, err := s.exerciseRepo.GetExercise(ctx, cmd.ExerciseId)
			if err != nil {
				s.logger.ErrorContext(ctx, "Failed to fetch target exercise for set re-parent ownership check",
					zap.String("exercise_id", cmd.ExerciseId.String()),
					zap.Error(err))
				return nil, err
			}
			if _, err := verifyExerciseParentOwnership(ctx, user, targetExercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true); err != nil {
				return nil, err
			}
		}
	}

	var prescriptionTargetTypePtr *valueobjects.PrescriptionTargetType
	if cmd.PrescriptionTargetType != nil {
		t := valueobjects.PrescriptionTargetType(*cmd.PrescriptionTargetType)
		prescriptionTargetTypePtr = &t
	}

	// Call the updated Set.Update with pointers
	if err = set.Update(
		indexPtr,
		setTypePtr,
		exerciseIdPtr,
		cmd.LoadGrams,
		cmd.Reps,
		cmd.DistanceMillimeters,
		cmd.DurationSeconds,
		cmd.RPE,
		prescriptionTargetTypePtr,
		cmd.PrescribedWeightGrams,
		cmd.PrescribedMinReps,
		cmd.PrescribedMaxReps,
		cmd.PrescribedPercent1RM,
	); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update set entity",
			zap.String("set_id", cmd.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	// Save to repo
	if err = s.setRepo.UpdateSet(ctx, set); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated set",
			zap.String("set_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncSets)
	notifyClientOfRoutineEdit(ctx, s.notificationSvc, s.planQueuer, user.Id, exercise, subjectUserId, SyncSets)

	s.logger.InfoContext(ctx, "Set updated successfully",
		zap.String("set_id", set.Id.String()))

	return dtos.ToSetDto(set), nil
}

func (s *SetService) Delete(
	ctx context.Context,
	id uuid.UUID) error {

	s.logger.InfoContext(ctx, "Deleting set", zap.String("set_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	set, err := s.setRepo.GetSet(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch set for deletion",
			zap.String("set_id", id.String()),
			zap.Error(err))
		return err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, set.ExerciseId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch parent exercise for set ownership check",
			zap.String("exercise_id", set.ExerciseId.String()),
			zap.Error(err))
		return err
	}

	subjectUserId, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true)
	if err != nil {
		return err
	}

	if err = s.setRepo.DeleteSet(ctx, set.Id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete set",
			zap.String("set_id", id.String()),
			zap.Error(err))
		return err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncSets)
	notifyClientOfRoutineEdit(ctx, s.notificationSvc, s.planQueuer, user.Id, exercise, subjectUserId, SyncSets)

	s.logger.InfoContext(ctx, "Set deleted successfully",
		zap.String("set_id", id.String()))

	return nil
}
