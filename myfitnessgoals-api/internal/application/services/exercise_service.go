package services

import (
	"context"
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

type ExerciseService struct {
	exerciseRepo         repositories.ExerciseRepository
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	workoutRepo          repositories.WorkoutRepository
	routineRepo          repositories.RoutineRepository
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
func (s *ExerciseService) WithPlanNotifier(queuer planChangeQueuer) *ExerciseService {
	s.planQueuer = queuer
	return s
}

func NewExerciseService(
	exerciseRepo repositories.ExerciseRepository,
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	workoutRepo repositories.WorkoutRepository,
	routineRepo repositories.RoutineRepository,
	contractRepo repositories.TrainingContractRepository,
	notificationService interfaces.NotificationService,
	activityRecorder interfaces.ActivityRecorder,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *ExerciseService {
	return &ExerciseService{
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: exerciseTemplateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notificationService,
		activityRec:          activityRecorder,
		dashboardCache:       dashboardCache,
		current:              current,
		logger:               logger,
	}
}

func (s *ExerciseService) Create(
	ctx context.Context,
	cmd *commands.CreateExerciseCommand) (*dtos.ExerciseDto, error) {

	s.logger.InfoContext(ctx, "Creating exercise",
		zap.String("title", cmd.Title),
		zap.Int("sets_count", len(cmd.Sets)))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	template, err := s.exerciseTemplateRepo.GetTemplate(ctx, cmd.ExerciseTemplateId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise template for modality validation",
			zap.String("template_id", cmd.ExerciseTemplateId.String()),
			zap.Error(err))
		return nil, err
	}

	for i := range cmd.Sets {
		setCmd := &cmd.Sets[i]
		if err = template.Modality.ValidateSetFields(setCmd.LoadGrams, setCmd.Reps, setCmd.DistanceMillimeters, setCmd.DurationSeconds); err != nil {
			s.logger.ErrorContext(ctx, "Set fields do not match exercise modality", zap.Error(err))
			return nil, TranslateError(ctx, err)
		}
	}

	// Create new exercise entity first - this validates required fields (routineId or workoutId)
	exercise, err := entities.NewExercise(
		cmd.Index,
		cmd.Title,
		cmd.Notes,
		cmd.RestSeconds,
		cmd.RoutineId,
		cmd.WorkoutId,
		cmd.ExerciseTemplateId,
		cmd.Sets,
	)

	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create exercise entity", zap.Error(err))
		return nil, err
	}

	// Verify parent ownership now that we know the exercise entity is valid
	subjectUserId, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true)
	if err != nil {
		return nil, err
	}

	// Persist exercise
	if err = s.exerciseRepo.CreateExercise(ctx, exercise); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save exercise",
			zap.String("exercise_id", exercise.Id.String()),
			zap.Error(err))
		return nil, err
	}

	// Sync notifications
	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncExercises)
	notifyClientOfRoutineEdit(ctx, s.notificationSvc, s.planQueuer, user.Id, exercise, subjectUserId, SyncExercises)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: subjectUserId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceExercise,
		ResourceId:    exercise.Id,
		Summary:       exercise.Title,
	})

	s.logger.InfoContext(ctx, "Exercise created successfully",
		zap.String("exercise_id", exercise.Id.String()))

	return dtos.ToExerciseDto(exercise, contextutils.GetLanguage(ctx)), nil
}

func (s *ExerciseService) Get(ctx context.Context, id uuid.UUID) (*dtos.ExerciseDto, error) {
	s.logger.InfoContext(ctx, "Fetching exercise", zap.String("exercise_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise",
			zap.String("exercise_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	if _, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, false); err != nil {
		return nil, err
	}

	return dtos.ToExerciseDto(exercise, contextutils.GetLanguage(ctx)), nil
}

func (s *ExerciseService) Update(
	ctx context.Context,
	cmd *commands.UpdateExerciseCommand) (*dtos.ExerciseDto, error) {

	s.logger.InfoContext(ctx, "Updating exercise", zap.String("exercise_id", cmd.Id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, cmd.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise for update",
			zap.String("exercise_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	subjectUserId, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true)
	if err != nil {
		return nil, err
	}

	if err = exercise.Update(cmd.Title); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update exercise entity",
			zap.String("exercise_id", cmd.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	if err = s.exerciseRepo.UpdateExercise(ctx, exercise); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated exercise",
			zap.String("exercise_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncExercises)
	notifyClientOfRoutineEdit(ctx, s.notificationSvc, s.planQueuer, user.Id, exercise, subjectUserId, SyncExercises)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: subjectUserId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionUpdated,
		ResourceType:  valueobjects.ActivityResourceExercise,
		ResourceId:    exercise.Id,
		Summary:       exercise.Title,
	})

	s.logger.InfoContext(ctx, "Exercise updated successfully",
		zap.String("exercise_id", exercise.Id.String()))

	return dtos.ToExerciseDto(exercise, contextutils.GetLanguage(ctx)), nil
}

func (s *ExerciseService) Delete(
	ctx context.Context,
	id uuid.UUID) error {

	s.logger.InfoContext(ctx, "Deleting exercise", zap.String("exercise_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	exercise, err := s.exerciseRepo.GetExercise(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise for deletion",
			zap.String("exercise_id", id.String()),
			zap.Error(err))
		return err
	}

	subjectUserId, err := verifyExerciseParentOwnership(ctx, user, exercise, s.workoutRepo, s.routineRepo, s.contractRepo, s.logger, true)
	if err != nil {
		return err
	}

	if err = s.exerciseRepo.DeleteExercise(ctx, exercise.Id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete exercise",
			zap.String("exercise_id", id.String()),
			zap.Error(err))
		return err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncExercises)
	notifyClientOfRoutineEdit(ctx, s.notificationSvc, s.planQueuer, user.Id, exercise, subjectUserId, SyncExercises)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: subjectUserId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionDeleted,
		ResourceType:  valueobjects.ActivityResourceExercise,
		ResourceId:    exercise.Id,
		Summary:       exercise.Title,
	})

	s.logger.InfoContext(ctx, "Exercise deleted successfully",
		zap.String("exercise_id", id.String()))

	return nil
}
