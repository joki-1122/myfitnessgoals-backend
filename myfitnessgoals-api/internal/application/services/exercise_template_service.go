package services

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ExerciseTemplateService struct {
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	notificationSvc      interfaces.NotificationService
	dashboardCache       interfaces.DashboardCache
	current              interfaces.CurrentUserService
	logger               logging.UnifiedLogger
}

func NewExerciseTemplate(
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	notificationService interfaces.NotificationService,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *ExerciseTemplateService {
	return &ExerciseTemplateService{
		exerciseTemplateRepo: exerciseTemplateRepo,
		notificationSvc:      notificationService,
		dashboardCache:       dashboardCache,
		current:              current,
		logger:               logger,
	}
}

func (s *ExerciseTemplateService) CreateExerciseTemplate(
	ctx context.Context,
	cmd *commands.CreateExerciseTemplateCommand) (uuid.UUID, error) {

	s.logger.InfoContext(ctx, "Creating exercise template", zap.String("name_en", cmd.NameEn))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return uuid.Nil, err
	}

	domainTemplate, err := entities.NewExerciseTemplate(
		cmd.NameEn, cmd.NameHr, cmd.DescriptionEn, cmd.DescriptionHr,
		cmd.Link, cmd.Modality, cmd.PrimaryMuscleGroups, cmd.SecondaryMuscleGroups, cmd.Equipments,
		user.Id,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create exercise template entity", zap.Error(err))
		return uuid.Nil, TranslateError(ctx, err)
	}

	if err := s.exerciseTemplateRepo.CreateTemplate(ctx, domainTemplate); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save exercise template",
			zap.String("template_id", domainTemplate.Id.String()),
			zap.Error(err))
		return uuid.Nil, err
	}

	if user.Type == entities.TrainerAccount {
		s.dashboardCache.InvalidateForTrainer(ctx, user.Id)
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncEmailTemplates)

	s.logger.InfoContext(ctx, "Exercise template created successfully",
		zap.String("template_id", domainTemplate.Id.String()),
		zap.String("created_by", user.Id.String()))

	return domainTemplate.Id, nil
}

func (s *ExerciseTemplateService) UpdateExerciseTemplate(
	ctx context.Context,
	cmd *commands.UpdateExerciseTemplateCommand) error {

	s.logger.InfoContext(ctx, "Updating exercise template",
		zap.String("template_id", cmd.Id.String()))

	template, err := s.exerciseTemplateRepo.GetTemplate(ctx, cmd.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise template for update",
			zap.String("template_id", cmd.Id.String()),
			zap.Error(err))
		return err
	}

	if err = template.Update(
		cmd.NameEn, cmd.NameHr, cmd.DescriptionEn, cmd.DescriptionHr,
		cmd.Link, cmd.Modality, cmd.PrimaryMuscleGroups, cmd.SecondaryMuscleGroups, cmd.Equipments,
	); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update exercise template entity",
			zap.String("template_id", cmd.Id.String()),
			zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err = s.exerciseTemplateRepo.UpdateTemplate(ctx, template); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated exercise template",
			zap.String("template_id", cmd.Id.String()),
			zap.Error(err))
		return err
	}

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	if user.Type == entities.TrainerAccount {
		s.dashboardCache.InvalidateForTrainer(ctx, user.Id)
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncEmailTemplates)

	s.logger.InfoContext(ctx, "Exercise template updated successfully",
		zap.String("template_id", template.Id.String()))

	return nil
}

func (s *ExerciseTemplateService) DeleteExerciseTemplate(
	ctx context.Context,
	id uuid.UUID) error {

	s.logger.InfoContext(ctx, "Deleting exercise template",
		zap.String("template_id", id.String()))

	template, err := s.exerciseTemplateRepo.GetTemplate(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise template for deletion",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return err
	}

	if err = s.exerciseTemplateRepo.DeleteTemplate(ctx, template.Id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete exercise template",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return err
	}

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	if user.Type == entities.TrainerAccount {
		s.dashboardCache.InvalidateForTrainer(ctx, user.Id)
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncEmailTemplates)

	s.logger.InfoContext(ctx, "Exercise template deleted successfully",
		zap.String("template_id", id.String()))

	return nil
}

func (s *ExerciseTemplateService) GetPaginated(ctx context.Context, page, pageSize int, search, muscleGroup, equipment string, mine *bool) (dtos.PaginatedResponse[dtos.ExerciseTemplateDto], error) {
	s.logger.InfoContext(ctx, "Fetching paginated exercise templates",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.String("search", search))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return dtos.PaginatedResponse[dtos.ExerciseTemplateDto]{}, err
	}

	templates, totalItems, err := s.exerciseTemplateRepo.GetPaginated(ctx, page, pageSize, search, muscleGroup, equipment, mine, user.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch paginated exercise templates", zap.Error(err))
		return dtos.PaginatedResponse[dtos.ExerciseTemplateDto]{}, err
	}

	lang := contextutils.GetLanguage(ctx)
	templateDtos := dtos.ToExerciseTemplateDTOs(templates, lang)
	response := dtos.NewPaginatedResponse(templateDtos, page, pageSize, totalItems)

	s.logger.InfoContext(ctx, "Fetched paginated exercise templates successfully",
		zap.Int64("total_items", totalItems),
		zap.Int("returned_count", len(templateDtos)))

	return response, nil
}
