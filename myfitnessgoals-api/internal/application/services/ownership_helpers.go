package services

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// routineSubjectUserId returns the client the routine belongs to for activity
// purposes: the assigned client when set, otherwise the creator (self-routine).
func routineSubjectUserId(routine *entities.Routine) uuid.UUID {
	if routine.UserId != nil {
		return *routine.UserId
	}
	return routine.CreatedBy
}

// verifyRoutineOwnership checks that the current user is authorised to access the routine.
// forWrite=true: only the creator can access (clients cannot modify assigned routines).
// forWrite=false: trainers can view their own routines; clients can view own or assigned.
func verifyRoutineOwnership(
	ctx context.Context,
	user *shared.CurrentUser,
	routine *entities.Routine,
	contractRepo repositories.TrainingContractRepository,
	logger logging.UnifiedLogger,
	forWrite bool,
) error {
	switch user.Type {
	case entities.TrainerAccount:
		if routine.CreatedBy != user.Id {
			return apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "routine_not_owned_by_trainer")
		}
		if routine.UserId != nil {
			hasActiveContract, err := contractRepo.HasActiveContract(ctx, *routine.UserId, user.Id)
			if err != nil {
				logger.ErrorContext(ctx, "Failed to check trainer-client contract for routine ownership",
					zap.String("trainer_id", user.Id.String()),
					zap.String("client_id", routine.UserId.String()),
					zap.Error(err))
				return err
			}
			if !hasActiveContract {
				return apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "no_active_contract_with_client")
			}
		}
	case entities.ClientAccount:
		ownedByClient := routine.CreatedBy == user.Id
		assignedToClient := routine.UserId != nil && *routine.UserId == user.Id
		if forWrite {
			if !ownedByClient {
				return apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "routine_not_owned_by_client")
			}
		} else {
			if !ownedByClient && !assignedToClient {
				return apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "routine_not_accessible_by_client")
			}
		}
	}
	return nil
}

// verifyExerciseParentOwnership checks that the current user is authorised to access the exercise's
// parent resource (workout or routine). forWrite controls whether clients are allowed to access
// routines assigned to them (read-only) or only their own (write). For workouts, only the owner
// can write; trainers with an active contract can read.
//
// On success it also returns the subject client the parent belongs to (the workout owner, or the
// routine's assigned client / creator), so callers can attribute activity without re-fetching.
func verifyExerciseParentOwnership(
	ctx context.Context,
	user *shared.CurrentUser,
	exercise *entities.Exercise,
	workoutRepo repositories.WorkoutRepository,
	routineRepo repositories.RoutineRepository,
	contractRepo repositories.TrainingContractRepository,
	logger logging.UnifiedLogger,
	forWrite bool,
) (uuid.UUID, error) {
	if exercise.WorkoutId != nil {
		workout, err := workoutRepo.GetWorkout(ctx, *exercise.WorkoutId)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to fetch parent workout for ownership check",
				zap.String("workout_id", exercise.WorkoutId.String()),
				zap.Error(err))
			return uuid.Nil, err
		}
		if workout.UserId == user.Id {
			return workout.UserId, nil
		}
		// For reads, trainers with an active contract can view exercises in client workouts
		if !forWrite && user.Type == entities.TrainerAccount {
			hasContract, err := contractRepo.HasActiveContract(ctx, workout.UserId, user.Id)
			if err != nil {
				logger.ErrorContext(ctx, "Failed to check trainer-client contract for workout exercise read",
					zap.String("trainer_id", user.Id.String()),
					zap.String("client_id", workout.UserId.String()),
					zap.Error(err))
				return uuid.Nil, err
			}
			if hasContract {
				return workout.UserId, nil
			}
		}
		return uuid.Nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "exercise_parent_workout_not_owned_by_user")
	}

	if exercise.RoutineId != nil {
		routine, err := routineRepo.GetRoutine(ctx, *exercise.RoutineId)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to fetch parent routine for ownership check",
				zap.String("routine_id", exercise.RoutineId.String()),
				zap.Error(err))
			return uuid.Nil, err
		}
		if err := verifyRoutineOwnership(ctx, user, routine, contractRepo, logger, forWrite); err != nil {
			return uuid.Nil, err
		}
		return routineSubjectUserId(routine), nil
	}

	return uuid.Nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "exercise_has_no_parent")
}
