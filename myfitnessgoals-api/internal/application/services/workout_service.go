package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type WorkoutService struct {
	workoutRepo          repositories.WorkoutRepository
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	contractRepo         repositories.TrainingContractRepository
	routineRepo          repositories.RoutineRepository
	programRepo          repositories.ProgramRepository
	personalRecordRepo   repositories.PersonalRecordRepository
	notificationSvc      interfaces.NotificationService
	activityRec          interfaces.ActivityRecorder
	dashboardCache       interfaces.DashboardCache
	current              interfaces.CurrentUserService
	logger               logging.UnifiedLogger
	completionNotifier   workoutCompletionNotifier
}

// workoutCompletionNotifier tells a client's trainers about a logged workout.
type workoutCompletionNotifier interface {
	NotifyWorkoutCompleted(ctx context.Context, workout *entities.Workout)
}

// notifyTrainersInBackground sends the trainer push without making the
// client's request wait on the database lookup and FCM. The context keeps its
// values (logging/trace fields) but not the request's cancellation, so the
// push still goes out after the response is written.
func (s *WorkoutService) notifyTrainersInBackground(ctx context.Context, workout *entities.Workout) {
	bgCtx := context.WithoutCancel(ctx)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.logger.ErrorContext(bgCtx, "Panic while notifying trainers of a workout",
					zap.Any("panic", r),
					zap.String("workout_id", workout.Id.String()))
			}
		}()
		s.completionNotifier.NotifyWorkoutCompleted(bgCtx, workout)
	}()
}

// WithCompletionNotifier enables the "client finished a workout" push to the
// client's trainers. Optional: without it, Create only sends silent syncs.
func (s *WorkoutService) WithCompletionNotifier(notifier workoutCompletionNotifier) *WorkoutService {
	s.completionNotifier = notifier
	return s
}

func NewWorkoutService(
	workoutRepo repositories.WorkoutRepository,
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	contractRepo repositories.TrainingContractRepository,
	routineRepo repositories.RoutineRepository,
	programRepo repositories.ProgramRepository,
	personalRecordRepo repositories.PersonalRecordRepository,
	notificationService interfaces.NotificationService,
	activityRecorder interfaces.ActivityRecorder,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *WorkoutService {
	return &WorkoutService{
		workoutRepo:          workoutRepo,
		exerciseTemplateRepo: exerciseTemplateRepo,
		contractRepo:         contractRepo,
		routineRepo:          routineRepo,
		programRepo:          programRepo,
		personalRecordRepo:   personalRecordRepo,
		notificationSvc:      notificationService,
		activityRec:          activityRecorder,
		dashboardCache:       dashboardCache,
		current:              current,
		logger:               logger,
	}
}

// getSyncAccountIds returns account IDs to sync for a workout.
// If the workout has a routine assigned by a trainer, both client and trainer are notified.
func (s *WorkoutService) getSyncAccountIds(ctx context.Context, clientId uuid.UUID, routineId *uuid.UUID) uuid.UUIDs {
	accountIds := uuid.UUIDs{clientId}

	if routineId == nil {
		return accountIds
	}

	// Resolves soft-deleted routines too: the workout outlives its source routine
	// and the trainer still sees it in the client's history.
	createdBy, err := s.routineRepo.GetRoutineCreatorId(ctx, *routineId)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to fetch routine creator for sync notification",
			zap.String("routine_id", routineId.String()),
			zap.Error(err))
		return accountIds
	}

	// Add trainer (CreatedBy) if different from client
	if createdBy != clientId {
		accountIds = append(accountIds, createdBy)
	}

	return accountIds
}

func (s *WorkoutService) Create(
	ctx context.Context,
	cmd *commands.CreateWorkoutCommand) (*dtos.WorkoutDto, error) {

	s.logger.InfoContext(ctx, "Creating workout",
		zap.String("title", cmd.Title),
		zap.Int("exercises_count", len(cmd.Exercises)))

	if err := validateExerciseSetModalities(ctx, s.exerciseTemplateRepo, s.logger, cmd.Exercises); err != nil {
		return nil, err
	}

	// Get current user from context
	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	// Create new workout entity with user ownership
	workout, err := entities.NewWorkout(cmd.Title, cmd.Description, user.Id, cmd.RoutineId, cmd.StartTime, cmd.EndTime, cmd.Exercises)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create workout entity", zap.Error(err))
		return nil, err
	}

	// If this workout fulfills a scheduled program session, fetch + validate +
	// complete it (catch-up: the session's date may be in the past) and persist
	// both atomically. Otherwise, persist the workout alone as before.
	var completedSession *entities.ScheduledSession
	if cmd.ScheduledSessionId != nil {
		session, err := s.programRepo.GetScheduledSession(ctx, *cmd.ScheduledSessionId)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to fetch scheduled session for workout completion",
				zap.String("session_id", cmd.ScheduledSessionId.String()),
				zap.Error(err))
			return nil, err
		}

		if session.ClientId != user.Id {
			return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
		}
		if workout.RoutineId == nil || *workout.RoutineId != session.RoutineId {
			return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "scheduled_session_routine_mismatch", map[string]interface{}{"session_id": session.Id.String()})
		}

		if err := session.Complete(workout.Id); err != nil {
			s.logger.ErrorContext(ctx, "Failed to complete scheduled session entity",
				zap.String("session_id", session.Id.String()),
				zap.Error(err))
			return nil, TranslateError(ctx, err)
		}
		completedSession = session

		if err := s.workoutRepo.CreateWorkoutAndCompleteSession(ctx, workout, session); err != nil {
			s.logger.ErrorContext(ctx, "Failed to save workout and complete session",
				zap.String("workout_id", workout.Id.String()),
				zap.String("session_id", session.Id.String()),
				zap.Error(err))
			return nil, err
		}
	} else if err = s.workoutRepo.CreateWorkout(ctx, workout); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save workout",
			zap.String("workout_id", workout.Id.String()),
			zap.Error(err))
		return nil, err
	}

	// Invalidate dashboard cache for the trainer (if routine assigned by a trainer)
	syncAccountIds := s.getSyncAccountIds(ctx, user.Id, workout.RoutineId)
	for _, id := range syncAccountIds {
		if id != user.Id {
			s.dashboardCache.InvalidateForTrainer(ctx, id)
		}
	}

	// Sync notifications to client and trainer (if routine assigned)
	_ = s.notificationSvc.SilentSync(ctx, syncAccountIds, SyncWorkouts)
	if completedSession != nil {
		_ = s.notificationSvc.SilentSync(ctx, syncAccountIds, SyncPrograms)
	}

	isDeload := completedSession != nil && completedSession.IsDeload
	newRecords := s.detectAndPersonalRecords(ctx, user.Id, workout, isDeload)
	if len(newRecords) > 0 {
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncPersonalRecords)
	}

	if s.completionNotifier != nil && user.Type == entities.ClientAccount {
		s.notifyTrainersInBackground(ctx, workout)
	}

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: workout.UserId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceWorkout,
		ResourceId:    workout.Id,
		Summary:       workout.Title,
	})

	s.logger.InfoContext(ctx, "Workout created successfully",
		zap.String("workout_id", workout.Id.String()),
		zap.String("user_id", user.Id.String()))

	workoutDto := dtos.ToWorkoutDto(workout, contextutils.GetLanguage(ctx))
	workoutDto.NewRecords = dtos.ToPersonalRecordDtosFromPointers(newRecords)
	return workoutDto, nil
}

// detectAndPersonalRecords compares the just-persisted workout's qualifying
// sets against the user's current bests and persists any new records. It is
// best-effort: detection/persistence failures are logged, never fail the
// workout write (matching this method's existing fire-and-forget conventions
// for sync/cache/activity side effects). isDeload short-circuits before any
// lookup, since a deload session can never produce a record.
func (s *WorkoutService) detectAndPersonalRecords(ctx context.Context, userId uuid.UUID, workout *entities.Workout, isDeload bool) []*entities.PersonalRecord {
	if isDeload {
		return nil
	}

	templateIds := make([]uuid.UUID, 0, len(workout.Exercises))
	seen := make(map[uuid.UUID]bool, len(workout.Exercises))
	for i := range workout.Exercises {
		templateId := workout.Exercises[i].ExerciseTemplateId
		if !seen[templateId] {
			seen[templateId] = true
			templateIds = append(templateIds, templateId)
		}
	}
	if len(templateIds) == 0 {
		return nil
	}

	templates, err := s.exerciseTemplateRepo.FindByIds(ctx, templateIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to fetch exercise templates for personal record detection",
			zap.String("workout_id", workout.Id.String()),
			zap.Error(err))
		return nil
	}

	currentBests, err := s.personalRecordRepo.GetCurrentBests(ctx, userId, templateIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to fetch current personal records for detection",
			zap.String("workout_id", workout.Id.String()),
			zap.Error(err))
		return nil
	}

	newRecords := detectNewPersonalRecords(userId, workout, templates, currentBests, isDeload)
	if len(newRecords) == 0 {
		return nil
	}

	if err := s.personalRecordRepo.CreateMany(ctx, newRecords); err != nil {
		s.logger.WarnContext(ctx, "Failed to persist new personal records",
			zap.String("workout_id", workout.Id.String()),
			zap.Error(err))
		return nil
	}

	return newRecords
}

func (s *WorkoutService) Update(
	ctx context.Context,
	cmd *commands.UpdateWorkoutCommand) (*dtos.WorkoutDto, error) {

	s.logger.InfoContext(ctx, "Updating workout",
		zap.String("workout_id", cmd.Id.String()),
		zap.Int("exercises_count", len(cmd.Exercises)))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	if len(cmd.Exercises) > 0 {
		if err := validateExerciseSetModalities(ctx, s.exerciseTemplateRepo, s.logger, cmd.Exercises); err != nil {
			return nil, err
		}
	}

	workout, err := s.workoutRepo.GetWorkout(ctx, cmd.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch workout for update",
			zap.String("workout_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	if workout.UserId != user.Id {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "workout_not_owned_by_user")
	}

	title := cmd.Title
	if err = workout.Update(&title, nil, nil, nil, cmd.Exercises); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update workout entity",
			zap.String("workout_id", cmd.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	if err = s.workoutRepo.UpdateWorkout(ctx, workout); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated workout",
			zap.String("workout_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	// Invalidate dashboard cache for the trainer (if routine assigned by a trainer)
	syncAccountIds := s.getSyncAccountIds(ctx, user.Id, workout.RoutineId)
	for _, id := range syncAccountIds {
		if id != user.Id {
			s.dashboardCache.InvalidateForTrainer(ctx, id)
		}
	}

	// Sync notifications to client and trainer (if routine assigned)
	_ = s.notificationSvc.SilentSync(ctx, syncAccountIds, SyncWorkouts)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: workout.UserId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionUpdated,
		ResourceType:  valueobjects.ActivityResourceWorkout,
		ResourceId:    workout.Id,
		Summary:       workout.Title,
	})

	s.logger.InfoContext(ctx, "Workout updated successfully",
		zap.String("workout_id", workout.Id.String()))

	workout.FilterDeleted()

	return dtos.ToWorkoutDto(workout, contextutils.GetLanguage(ctx)), nil
}

func (s *WorkoutService) Delete(
	ctx context.Context,
	id uuid.UUID) error {

	s.logger.InfoContext(ctx, "Deleting workout", zap.String("workout_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	workout, err := s.workoutRepo.GetWorkout(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch workout for deletion",
			zap.String("workout_id", id.String()),
			zap.Error(err))
		return err
	}

	if workout.UserId != user.Id {
		return apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "workout_not_owned_by_user")
	}

	reopenedSessions, err := s.workoutRepo.DeleteWorkout(ctx, workout.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete workout",
			zap.String("workout_id", id.String()),
			zap.Error(err))
		return err
	}

	// Invalidate dashboard cache for the trainer (if routine assigned by a trainer)
	syncAccountIds := s.getSyncAccountIds(ctx, user.Id, workout.RoutineId)
	for _, id := range syncAccountIds {
		if id != user.Id {
			s.dashboardCache.InvalidateForTrainer(ctx, id)
		}
	}

	_ = s.notificationSvc.SilentSync(ctx, syncAccountIds, SyncWorkouts)
	if reopenedSessions > 0 {
		// The calendar changed too: the session this workout completed is open again.
		_ = s.notificationSvc.SilentSync(ctx, syncAccountIds, SyncPrograms)
	}

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: workout.UserId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionDeleted,
		ResourceType:  valueobjects.ActivityResourceWorkout,
		ResourceId:    workout.Id,
		Summary:       workout.Title,
	})

	s.logger.InfoContext(ctx, "Workout deleted successfully",
		zap.String("workout_id", id.String()))

	return nil
}

func (s *WorkoutService) Get(ctx context.Context, id uuid.UUID) (*dtos.WorkoutDto, error) {
	s.logger.InfoContext(ctx, "Fetching workout", zap.String("workout_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	workout, err := s.workoutRepo.GetWorkout(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch workout",
			zap.String("workout_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	if workout.UserId != user.Id {
		// Trainers with an active contract can view their client's workout
		if user.Type != entities.TrainerAccount {
			return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "workout_not_owned_by_user")
		}
		hasContract, err := s.contractRepo.HasActiveContract(ctx, workout.UserId, user.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check trainer-client contract for workout get",
				zap.String("trainer_id", user.Id.String()),
				zap.String("client_id", workout.UserId.String()),
				zap.Error(err))
			return nil, err
		}
		if !hasContract {
			return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "no_active_contract_with_workout_owner")
		}
	}

	return dtos.ToWorkoutDto(workout, contextutils.GetLanguage(ctx)), nil
}

func (s *WorkoutService) GetPaginated(ctx context.Context, page, pageSize int, search string, userId *uuid.UUID, dateFrom, dateTo *time.Time) (dtos.PaginatedResponse[dtos.WorkoutDto], error) {
	s.logger.InfoContext(ctx, "Fetching paginated workouts",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.String("search", search))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return dtos.PaginatedResponse[dtos.WorkoutDto]{}, err
	}

	// Determine target user ID
	targetUserId := user.Id
	if userId != nil && *userId != user.Id {
		// Requesting another user's workouts - verify authorization
		if user.Type != entities.TrainerAccount {
			s.logger.WarnContext(ctx, "Non-trainer attempted to access another user's workouts",
				zap.String("requester_id", user.Id.String()),
				zap.String("target_user_id", userId.String()))
			return dtos.PaginatedResponse[dtos.WorkoutDto]{}, apperrors.NewForbiddenError(
				apperrors.ErrUnauthorizedContractAccess,
				"only_trainers_can_view_client_workouts",
			)
		}

		// Check if trainer has an active contract with the client
		hasContract, err := s.contractRepo.HasActiveContract(ctx, *userId, user.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check trainer-client contract",
				zap.String("trainer_id", user.Id.String()),
				zap.String("client_id", userId.String()),
				zap.Error(err))
			return dtos.PaginatedResponse[dtos.WorkoutDto]{}, err
		}

		if !hasContract {
			s.logger.WarnContext(ctx, "Trainer attempted to access workouts without active contract",
				zap.String("trainer_id", user.Id.String()),
				zap.String("client_id", userId.String()))
			return dtos.PaginatedResponse[dtos.WorkoutDto]{}, apperrors.NewForbiddenError(
				apperrors.ErrUnauthorizedContractAccess,
				"no_active_contract_with_client",
			)
		}

		targetUserId = *userId
	}

	workouts, totalItems, err := s.workoutRepo.GetPaginated(ctx, targetUserId, page, pageSize, search, dateFrom, dateTo)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch paginated workouts",
			zap.String("user_id", targetUserId.String()),
			zap.Error(err))
		return dtos.PaginatedResponse[dtos.WorkoutDto]{}, err
	}

	workoutDtos := dtos.ToWorkoutDtos(workouts, contextutils.GetLanguage(ctx))
	response := dtos.NewPaginatedResponse(workoutDtos, page, pageSize, totalItems)

	s.logger.InfoContext(ctx, "Fetched paginated workouts successfully",
		zap.Int64("total_items", totalItems),
		zap.Int("returned_count", len(workoutDtos)))

	return response, nil
}

func (s *WorkoutService) GetLastForRoutine(ctx context.Context, routineId, clientId uuid.UUID) (*dtos.WorkoutDto, error) {
	s.logger.InfoContext(ctx, "Fetching last workout for routine",
		zap.String("routine_id", routineId.String()),
		zap.String("client_id", clientId.String()))

	trainer, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	if trainer.Type != entities.TrainerAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "only_trainers_can_fetch_last_workout")
	}

	hasContract, err := s.contractRepo.HasActiveContract(ctx, clientId, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check trainer-client contract",
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return nil, err
	}
	if !hasContract {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "no_active_contract_with_client")
	}

	workout, err := s.workoutRepo.GetLastByRoutineAndUser(ctx, routineId, clientId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch last workout for routine",
			zap.String("routine_id", routineId.String()),
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return nil, err
	}

	if workout == nil {
		return nil, nil
	}

	return dtos.ToWorkoutDto(workout, contextutils.GetLanguage(ctx)), nil
}
