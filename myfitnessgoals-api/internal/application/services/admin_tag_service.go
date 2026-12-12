package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// Ensure compile-time interface compliance.
var _ interfaces.AdminTagService = (*AdminTagService)(nil)

type AdminTagService struct {
	tagRepo repositories.TrainerTagRepository
	logger  logging.UnifiedLogger
}

func NewAdminTagService(
	tagRepo repositories.TrainerTagRepository,
	logger logging.UnifiedLogger,
) *AdminTagService {
	return &AdminTagService{
		tagRepo: tagRepo,
		logger:  logger,
	}
}

func (s *AdminTagService) GetAllTags(ctx context.Context) ([]dtos.AdminTrainerTagDto, error) {
	tags, err := s.tagRepo.GetAll(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get all trainer tags", zap.Error(err))
		return nil, err
	}
	return dtos.ToAdminTrainerTagDtos(tags), nil
}

func (s *AdminTagService) CreateTag(ctx context.Context, slug, nameEn, nameHr, category, icon string, sortOrder int) (*dtos.AdminTrainerTagDto, error) {
	s.logger.InfoContext(ctx, "Creating trainer tag", zap.String("slug", slug))

	// Check slug uniqueness
	exists, err := s.tagRepo.SlugExists(ctx, slug, nil)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check tag slug uniqueness", zap.Error(err))
		return nil, err
	}
	if exists {
		return nil, apperrors.NewConflictError(apperrors.ErrSlugAlreadyTaken, "slug_already_taken")
	}

	tag, err := entities.NewTrainerTag(slug, nameEn, nameHr, category, icon, sortOrder)
	if err != nil {
		return nil, err
	}

	if err := s.tagRepo.Create(ctx, tag); err != nil {
		s.logger.ErrorContext(ctx, "Failed to create trainer tag",
			zap.String("tag_id", tag.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.logger.InfoContext(ctx, "Trainer tag created successfully",
		zap.String("tag_id", tag.Id.String()),
		zap.String("slug", slug))

	return dtos.ToAdminTrainerTagDto(tag), nil
}

func (s *AdminTagService) UpdateTag(ctx context.Context, id uuid.UUID, slug, nameEn, nameHr, category, icon string, sortOrder int) (*dtos.AdminTrainerTagDto, error) {
	s.logger.InfoContext(ctx, "Updating trainer tag", zap.String("tag_id", id.String()))

	tag, err := s.tagRepo.GetById(ctx, id)
	if err != nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrTagNotFound, "tag_not_found")
	}

	// Check slug uniqueness if slug changed
	if slug != tag.Slug {
		exists, err := s.tagRepo.SlugExists(ctx, slug, &id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check tag slug uniqueness", zap.Error(err))
			return nil, err
		}
		if exists {
			return nil, apperrors.NewConflictError(apperrors.ErrSlugAlreadyTaken, "slug_already_taken")
		}
	}

	tag.Slug = slug
	tag.NameEn = nameEn
	tag.NameHr = nameHr
	tag.Category = category
	tag.Icon = icon
	tag.SortOrder = sortOrder
	tag.UpdatedAt = time.Now().UTC()

	if err := s.tagRepo.Update(ctx, tag); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update trainer tag",
			zap.String("tag_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	s.logger.InfoContext(ctx, "Trainer tag updated successfully",
		zap.String("tag_id", id.String()))

	return dtos.ToAdminTrainerTagDto(tag), nil
}

func (s *AdminTagService) DeleteTag(ctx context.Context, id uuid.UUID) error {
	s.logger.InfoContext(ctx, "Deleting trainer tag", zap.String("tag_id", id.String()))

	_, err := s.tagRepo.GetById(ctx, id)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrTagNotFound, "tag_not_found")
	}

	if err := s.tagRepo.Delete(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete trainer tag",
			zap.String("tag_id", id.String()),
			zap.Error(err))
		return err
	}

	s.logger.InfoContext(ctx, "Trainer tag deleted successfully",
		zap.String("tag_id", id.String()))

	return nil
}
