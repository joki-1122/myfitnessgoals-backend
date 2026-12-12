package services

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"strings"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type RoutineService struct {
	routineRepo          repositories.RoutineRepository
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	contractRepo         repositories.TrainingContractRepository
	notificationSvc      interfaces.NotificationService
	activityRec          interfaces.ActivityRecorder
	dashboardCache       interfaces.DashboardCache
	current              interfaces.CurrentUserService
	logger               logging.UnifiedLogger
	planQueuer           planChangeQueuer
}

// WithPlanNotifier enables the debounced "your coach updated your plan" push
// when a coach changes a client's plan. Optional: without it only silent syncs
// are sent.
func (s *RoutineService) WithPlanNotifier(queuer planChangeQueuer) *RoutineService {
	s.planQueuer = queuer
	return s
}

func NewRoutineService(
	routineRepo repositories.RoutineRepository,
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	contractRepo repositories.TrainingContractRepository,
	notificationService interfaces.NotificationService,
	activityRecorder interfaces.ActivityRecorder,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *RoutineService {
	return &RoutineService{
		routineRepo:          routineRepo,
		exerciseTemplateRepo: exerciseTemplateRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notificationService,
		activityRec:          activityRecorder,
		dashboardCache:       dashboardCache,
		current:              current,
		logger:               logger,
	}
}

func (s *RoutineService) Create(
	ctx context.Context,
	command *commands.CreateRoutineCommand) (*dtos.RoutineDto, error) {

	s.logger.InfoContext(ctx, "Creating routine",
		zap.String("title", command.Title),
		zap.Int("exercises_count", len(command.Exercises)))

	if err := s.validateExerciseSetModalities(ctx, command.Exercises); err != nil {
		return nil, err
	}

	// Get current user from context (who is creating the routine)
	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	// Create routine for the specified client
	routine, err := entities.NewRoutine(command.Title, command.ClientId, user.Id, command.Exercises)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create routine entity", zap.Error(err))
		return nil, err
	}

	if err = s.routineRepo.CreateRoutine(ctx, routine); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save routine",
			zap.String("routine_id", routine.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, user.Id)

	_ = s.notificationSvc.SilentSync(ctx, routineSyncAccountIds(user.Id, routine), SyncRoutines)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: routineSubjectUserId(routine),
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceRoutine,
		ResourceId:    routine.Id,
		Summary:       routine.Title,
	})

	s.logger.InfoContext(ctx, "Routine created successfully",
		zap.String("routine_id", routine.Id.String()),
		zap.String("created_by", user.Id.String()))

	return dtos.ToRoutineDTO(routine, contextutils.GetLanguage(ctx)), nil
}

func (s *RoutineService) Get(
	ctx context.Context,
	id uuid.UUID) (*dtos.RoutineDto, error) {

	s.logger.InfoContext(ctx, "Fetching routine", zap.String("routine_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	routine, err := s.routineRepo.GetRoutine(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch routine",
			zap.String("routine_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	if err := verifyRoutineOwnership(ctx, user, routine, s.contractRepo, s.logger, false); err != nil {
		return nil, err
	}

	return dtos.ToRoutineDTO(routine, contextutils.GetLanguage(ctx)), nil
}

func (s *RoutineService) Update(
	ctx context.Context,
	cmd *commands.UpdateRotuineCommand) (*dtos.RoutineDto, error) {

	s.logger.InfoContext(ctx, "Updating routine", zap.String("routine_id", cmd.Id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	if len(cmd.Exercises) > 0 {
		if err := s.validateExerciseSetModalities(ctx, cmd.Exercises); err != nil {
			return nil, err
		}
	}

	routine, err := s.routineRepo.GetRoutine(ctx, cmd.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch routine for update",
			zap.String("routine_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	if err := verifyRoutineOwnership(ctx, user, routine, s.contractRepo, s.logger, true); err != nil {
		return nil, err
	}

	if err = routine.Update(cmd.Title, cmd.Exercises); err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to update routine entity", err,
			zap.String("routine_id", cmd.Id.String()))
		return nil, TranslateError(ctx, err)
	}

	if err = s.routineRepo.UpdateRoutine(ctx, routine); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated routine",
			zap.String("routine_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, user.Id)

	_ = s.notificationSvc.SilentSync(ctx, routineSyncAccountIds(user.Id, routine), SyncRoutines)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, user.Id, routine.UserId, repositories.PlanChangeUpdated, repositories.PlanSubjectRoutine, routine.Id)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: routineSubjectUserId(routine),
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionUpdated,
		ResourceType:  valueobjects.ActivityResourceRoutine,
		ResourceId:    routine.Id,
		Summary:       routine.Title,
	})

	s.logger.InfoContext(ctx, "Routine updated successfully",
		zap.String("routine_id", routine.Id.String()))

	routine.FilterDeleted()

	return dtos.ToRoutineDTO(routine, contextutils.GetLanguage(ctx)), nil
}

func (s *RoutineService) Delete(
	ctx context.Context,
	id uuid.UUID) error {

	s.logger.InfoContext(ctx, "Deleting routine", zap.String("routine_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	routine, err := s.routineRepo.GetRoutine(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch routine for deletion",
			zap.String("routine_id", id.String()),
			zap.Error(err))
		return err
	}

	if err := verifyRoutineOwnership(ctx, user, routine, s.contractRepo, s.logger, true); err != nil {
		return err
	}

	if err = s.routineRepo.DeleteRoutine(ctx, routine.Id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete routine",
			zap.String("routine_id", id.String()),
			zap.Error(err))
		return err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, user.Id)

	_ = s.notificationSvc.SilentSync(ctx, routineSyncAccountIds(user.Id, routine), SyncRoutines)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: routineSubjectUserId(routine),
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionDeleted,
		ResourceType:  valueobjects.ActivityResourceRoutine,
		ResourceId:    routine.Id,
		Summary:       routine.Title,
	})

	s.logger.InfoContext(ctx, "Routine deleted successfully",
		zap.String("routine_id", id.String()))

	return nil
}

func (s *RoutineService) GetPaginated(ctx context.Context, page, pageSize int, search string, assigned *string, filterUserId, filterCreatedBy *uuid.UUID) (dtos.PaginatedResponse[dtos.RoutineDto], error) {
	s.logger.InfoContext(ctx, "Fetching paginated routines",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.String("search", search))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return dtos.PaginatedResponse[dtos.RoutineDto]{}, err
	}

	routines, totalItems, err := s.routineRepo.GetPaginated(ctx, user.Id, user.Type, page, pageSize, search, assigned, filterUserId, filterCreatedBy)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch paginated routines",
			zap.String("user_id", user.Id.String()),
			zap.Error(err))
		return dtos.PaginatedResponse[dtos.RoutineDto]{}, err
	}

	routineDtos := dtos.ToRoutineDTOs(routines, contextutils.GetLanguage(ctx))
	response := dtos.NewPaginatedResponse(routineDtos, page, pageSize, totalItems)

	s.logger.InfoContext(ctx, "Fetched paginated routines successfully",
		zap.Int64("total_items", totalItems),
		zap.Int("returned_count", len(routineDtos)))

	return response, nil
}

func (s *RoutineService) AssignToClient(
	ctx context.Context,
	cmd *commands.AssignRoutineToClientCommand) (*dtos.RoutineDto, error) {

	s.logger.InfoContext(ctx, "Assigning routine to client",
		zap.String("routine_id", cmd.RoutineId.String()),
		zap.String("client_id", cmd.ClientId.String()))

	// Get current trainer from context
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	// Validate trainer has active contract with client
	hasActiveContract, err := s.contractRepo.HasActiveContract(ctx, cmd.ClientId, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check trainer-client contract",
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("client_id", cmd.ClientId.String()),
			zap.Error(err))
		return nil, err
	}
	if !hasActiveContract {
		s.logger.WarnContext(ctx, "Routine assignment rejected - no active contract",
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("client_id", cmd.ClientId.String()))
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "no_active_contract_with_client")
	}

	// Get original routine to check for duplicate assignment
	original, err := s.routineRepo.GetRoutine(ctx, cmd.RoutineId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch original routine",
			zap.String("routine_id", cmd.RoutineId.String()),
			zap.Error(err))
		return nil, err
	}

	// Check if routine is already assigned to this client
	isAlreadyAssigned, err := s.routineRepo.IsRoutineAssignedToClient(ctx, cmd.ClientId, trainer.Id, original.Title)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check duplicate routine assignment",
			zap.String("client_id", cmd.ClientId.String()),
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("title", original.Title),
			zap.Error(err))
		return nil, err
	}
	if isAlreadyAssigned {
		s.logger.WarnContext(ctx, "Routine assignment rejected - already assigned to client",
			zap.String("routine_id", cmd.RoutineId.String()),
			zap.String("client_id", cmd.ClientId.String()),
			zap.String("title", original.Title))
		return nil, apperrors.NewConflictError(apperrors.ErrRoutineAlreadyAssigned, "routine_already_assigned_to_client")
	}

	// Convert exercises from entities to commands for the new routine
	exerciseCommands := make([]commands.CreateExerciseCommand, len(original.Exercises))
	for i := range original.Exercises {
		exercise := &original.Exercises[i]
		// Convert sets from entities to commands
		setCommands := make([]commands.CreateSetCommand, len(exercise.Sets))
		for j := range exercise.Sets {
			set := &exercise.Sets[j]
			var loadGrams *int
			if set.LoadInGrams != nil {
				load := int(*set.LoadInGrams)
				loadGrams = &load
			}

			var distanceMillimeters *int
			if set.DistanceInMillimeters != nil {
				distance := int(*set.DistanceInMillimeters)
				distanceMillimeters = &distance
			}

			var rpe *int
			if set.RPE != nil {
				rpeVal := int(*set.RPE)
				rpe = &rpeVal
			}

			var prescribedWeightGrams *int
			if set.PrescribedWeightInGrams != nil {
				v := int(*set.PrescribedWeightInGrams)
				prescribedWeightGrams = &v
			}
			prescriptionTargetType := string(set.PrescriptionTargetType)

			setCommands[j] = commands.CreateSetCommand{
				Index:               set.Index,
				Type:                string(set.Type),
				ExerciseId:          exercise.Id, // Will be replaced with new exercise ID
				LoadGrams:           loadGrams,
				Reps:                set.Reps,
				DistanceMillimeters: distanceMillimeters,
				DurationSeconds:     set.DurationInSeconds,
				RPE:                 rpe,

				PrescriptionTargetType: &prescriptionTargetType,
				PrescribedWeightGrams:  prescribedWeightGrams,
				PrescribedMinReps:      set.PrescribedMinReps,
				PrescribedMaxReps:      set.PrescribedMaxReps,
				PrescribedPercent1RM:   set.PrescribedPercent1RM,
			}
		}

		exerciseCommands[i] = commands.CreateExerciseCommand{
			Index:              exercise.Index,
			Title:              exercise.Title,
			Notes:              exercise.Notes,
			RestSeconds:        exercise.RestSeconds,
			ExerciseTemplateId: exercise.ExerciseTemplateId,
			Sets:               setCommands,
		}
	}

	// Create new routine assigned to the client (copy)
	routine, err := entities.NewRoutine(
		original.Title,
		&cmd.ClientId,
		trainer.Id,
		exerciseCommands,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create routine copy",
			zap.String("original_routine_id", cmd.RoutineId.String()),
			zap.Error(err))
		return nil, err
	}

	// Save the new routine
	if err = s.routineRepo.CreateRoutine(ctx, routine); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save assigned routine",
			zap.String("routine_id", routine.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, trainer.Id)

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncRoutines)

	if s.planQueuer != nil {
		// The client's devices sync right away; the visible push is debounced
		// so an assign followed by quick edits yields one "new plan" push.
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{cmd.ClientId}, SyncRoutines)
		queuePlanChangeIfCoachEdit(ctx, s.planQueuer, trainer.Id, &cmd.ClientId, repositories.PlanChangeAssigned, repositories.PlanSubjectRoutine, routine.Id)
	} else {
		trainerName := strings.TrimSpace(trainer.GetFullName())
		if trainerName == "" {
			err = s.notificationSvc.PushSyncWithId(
				ctx, uuid.UUIDs{cmd.ClientId},
				localization.KeyRoutineAssignedTitle,
				localization.KeyRoutineAssignedBody,
				routine.Id, SyncRoutines,
			)
		} else {
			err = s.notificationSvc.PushSyncWithIdTemplate(
				ctx, uuid.UUIDs{cmd.ClientId},
				localization.KeyRoutineAssignedTitle,
				localization.KeyRoutineAssignedBodyWithTrainerName,
				routine.Id, SyncRoutines,
				trainerName,
			)
		}
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to send push notification to client",
				zap.Error(err),
				zap.String("client_id", cmd.ClientId.String()))
		}
	}

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: routineSubjectUserId(routine),
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceRoutine,
		ResourceId:    routine.Id,
		Summary:       routine.Title,
	})

	s.logger.InfoContext(ctx, "Routine assigned to client successfully",
		zap.String("new_routine_id", routine.Id.String()),
		zap.String("original_routine_id", cmd.RoutineId.String()),
		zap.String("client_id", cmd.ClientId.String()))

	return dtos.ToRoutineDTO(routine, contextutils.GetLanguage(ctx)), nil
}

func (s *RoutineService) validateExerciseSetModalities(ctx context.Context, exerciseCommands []commands.CreateExerciseCommand) error {
	return validateExerciseSetModalities(ctx, s.exerciseTemplateRepo, s.logger, exerciseCommands)
}

// routineSyncAccountIds returns the distinct accounts whose devices must re-sync
// after a routine mutation: the user who made the change, the trainer who created
// the routine, and the client it is assigned to (if any). The assigned client is
// essential — without it, a trainer's edit/delete only reaches the client on the
// next full sync (i.e. when they close and reopen the app).
func routineSyncAccountIds(actorId uuid.UUID, routine *entities.Routine) uuid.UUIDs {
	ids := uuid.UUIDs{}
	seen := make(map[uuid.UUID]bool)
	add := func(id uuid.UUID) {
		if id == uuid.Nil || seen[id] {
			return
		}
		seen[id] = true
		ids = append(ids, id)
	}

	add(actorId)
	add(routine.CreatedBy)
	if routine.UserId != nil {
		add(*routine.UserId)
	}

	return ids
}
