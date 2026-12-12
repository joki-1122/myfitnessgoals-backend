package services

import (
	"context"
	"mime/multipart"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

var _ interfaces.AdminExerciseTemplateService = (*AdminExerciseTemplateService)(nil)

type AdminExerciseTemplateService struct {
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	uploadSvc            objectstorage.UploadService
	logger               logging.UnifiedLogger
}

func NewAdminExerciseTemplate(
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	uploadSvc objectstorage.UploadService,
	logger logging.UnifiedLogger,
) *AdminExerciseTemplateService {
	return &AdminExerciseTemplateService{
		exerciseTemplateRepo: exerciseTemplateRepo,
		uploadSvc:            uploadSvc,
		logger:               logger,
	}
}

func (s *AdminExerciseTemplateService) CreateSystemTemplate(
	ctx context.Context,
	cmd *commands.CreateExerciseTemplateCommand) (uuid.UUID, error) {

	s.logger.InfoContext(ctx, "Admin creating system exercise template", zap.String("name_en", cmd.NameEn))

	domainTemplate, err := entities.NewSystemExerciseTemplate(
		cmd.NameEn, cmd.NameHr, cmd.DescriptionEn, cmd.DescriptionHr,
		cmd.Link, cmd.Modality, cmd.PrimaryMuscleGroups, cmd.SecondaryMuscleGroups, cmd.Equipments,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create system exercise template entity", zap.Error(err))
		return uuid.Nil, TranslateError(ctx, err)
	}

	if err := s.exerciseTemplateRepo.CreateTemplate(ctx, domainTemplate); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save system exercise template",
			zap.String("template_id", domainTemplate.Id.String()),
			zap.Error(err))
		return uuid.Nil, err
	}

	s.logger.InfoContext(ctx, "System exercise template created successfully",
		zap.String("template_id", domainTemplate.Id.String()))

	return domainTemplate.Id, nil
}

func (s *AdminExerciseTemplateService) UpdateSystemTemplate(
	ctx context.Context,
	cmd *commands.UpdateExerciseTemplateCommand) error {

	s.logger.InfoContext(ctx, "Admin updating system exercise template",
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

	s.logger.InfoContext(ctx, "System exercise template updated successfully",
		zap.String("template_id", template.Id.String()))

	return nil
}

func (s *AdminExerciseTemplateService) DeleteSystemTemplate(
	ctx context.Context,
	id uuid.UUID) error {

	s.logger.InfoContext(ctx, "Admin deleting system exercise template",
		zap.String("template_id", id.String()))

	template, err := s.exerciseTemplateRepo.GetTemplate(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise template for deletion",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return err
	}

	if template.CreatedBy != nil {
		return apperrors.NewNotFoundError(apperrors.ErrExerciseNotFound, "system_exercise_template_not_found")
	}

	if err := s.exerciseTemplateRepo.DeleteTemplate(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete exercise template",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return err
	}

	s.logger.InfoContext(ctx, "System exercise template deleted successfully",
		zap.String("template_id", id.String()))

	return nil
}

func (s *AdminExerciseTemplateService) GetPaginatedSystemTemplates(
	ctx context.Context,
	page, pageSize int,
	search, muscleGroup, equipment string) (dtos.PaginatedResponse[dtos.AdminExerciseTemplateDto], error) {

	s.logger.InfoContext(ctx, "Fetching paginated system exercise templates",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.String("search", search),
		zap.String("muscle_group", muscleGroup),
		zap.String("equipment", equipment))

	templates, totalItems, err := s.exerciseTemplateRepo.GetPaginatedAdmin(ctx, page, pageSize, search, muscleGroup, equipment)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch paginated system exercise templates", zap.Error(err))
		return dtos.PaginatedResponse[dtos.AdminExerciseTemplateDto]{}, err
	}

	templateDtos := dtos.ToAdminExerciseTemplateDTOs(templates)
	response := dtos.NewPaginatedResponse(templateDtos, page, pageSize, totalItems)

	s.logger.InfoContext(ctx, "Fetched paginated system exercise templates successfully",
		zap.Int64("total_items", totalItems),
		zap.Int("returned_count", len(templateDtos)))

	return response, nil
}

func (s *AdminExerciseTemplateService) UploadTemplateImage(
	ctx context.Context,
	id uuid.UUID,
	file *multipart.FileHeader) (string, error) {

	s.logger.InfoContext(ctx, "Uploading exercise template image",
		zap.String("template_id", id.String()))

	template, err := s.exerciseTemplateRepo.GetTemplate(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch exercise template for image upload",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return "", err
	}

	oldImageUrl := template.ImageUrl

	imageUrl, err := s.uploadSvc.UploadFile(ctx, file, "exercise-templates")
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to upload exercise template image",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return "", err
	}

	if err := s.exerciseTemplateRepo.UpdateTemplateImage(ctx, id, imageUrl); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save exercise template image URL",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return "", err
	}

	if oldImageUrl != nil {
		if err := s.uploadSvc.DeleteFileByURL(ctx, *oldImageUrl); err != nil {
			s.logger.ErrorContext(ctx, "Failed to delete old exercise template image — orphaned in storage",
				zap.String("template_id", id.String()),
				zap.String("old_image_url", *oldImageUrl),
				zap.Error(err))
		}
	}

	s.logger.InfoContext(ctx, "Exercise template image uploaded successfully",
		zap.String("template_id", id.String()),
		zap.String("image_url", imageUrl))

	return imageUrl, nil
}
