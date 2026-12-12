package db

import (
	"context"
	"strings"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

type GormExerciseTemplateRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewExerciseTemplateRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.ExerciseTemplateRepository {
	return &GormExerciseTemplateRepository{db: db, logger: logger}
}

func (repo *GormExerciseTemplateRepository) CreateTemplate(ctx context.Context, template *entities.ExerciseTemplate) error {
	dbTemplate := toDbExerciseTemplate(template)

	if err := repo.db.WithContext(ctx).Create(dbTemplate).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create exercise template",
			zap.String("template_id", template.Id.String()),
			zap.String("name_en", template.NameEn),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormExerciseTemplateRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID) ([]entities.ExerciseTemplate, error) {

	var dbExerciseTemplates []ExerciseTemplate

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "").
		IsDeleted(isDeleted, "")

	builder.db = builder.db.Where("created_by IS NULL OR created_by = ?", userId)

	if err := builder.db.
		Order("updated_at ASC").
		Limit(chunk).
		Find(&dbExerciseTemplates).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync exercise templates",
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	exercises := toExerciseTemplates(dbExerciseTemplates)
	return exercises, nil
}

func (repo *GormExerciseTemplateRepository) GetTemplate(ctx context.Context, id uuid.UUID) (*entities.ExerciseTemplate, error) {
	var dbExerciseTemplate ExerciseTemplate

	if err := repo.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&dbExerciseTemplate).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get exercise template",
			zap.String("template_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	template := toExerciseTemplate(&dbExerciseTemplate)
	return template, nil
}

func (repo *GormExerciseTemplateRepository) UpdateTemplate(ctx context.Context, template *entities.ExerciseTemplate) error {
	dbTemplate := toDbExerciseTemplate(template)

	result := repo.db.WithContext(ctx).Save(dbTemplate)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to update exercise template",
			zap.String("template_id", template.Id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}

func (repo *GormExerciseTemplateRepository) UpdateTemplateImage(ctx context.Context, id uuid.UUID, imageUrl string) error {
	result := repo.db.WithContext(ctx).
		Model(&ExerciseTemplate{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{"image_url": imageUrl, "updated_at": time.Now().UTC()})
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to update exercise template image",
			zap.String("template_id", id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}

func (repo *GormExerciseTemplateRepository) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	result := repo.db.WithContext(ctx).Where("id = ?", id).Delete(&ExerciseTemplate{})
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete exercise template",
			zap.String("template_id", id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}

func (repo *GormExerciseTemplateRepository) GetPaginated(
	ctx context.Context,
	page, pageSize int,
	search, muscleGroup, equipment string,
	mine *bool,
	userId uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {

	var dbTemplates []ExerciseTemplate

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	isDeleted := false
	builder.IsDeleted(&isDeleted, "")

	switch {
	case mine != nil && *mine:
		builder.db = builder.db.Where("created_by = ?", userId)
	case mine != nil && !*mine:
		builder.db = builder.db.Where("created_by IS NULL")
	default:
		builder.db = builder.db.Where("created_by IS NULL OR created_by = ?", userId)
	}

	if search != "" {
		searchPattern := "%" + search + "%"
		builder.db = builder.db.Where(
			"name_en ILIKE ? OR description_en ILIKE ? OR name_hr ILIKE ? OR description_hr ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	if muscleGroup != "" {
		builder.db = builder.db.Where("primary_muscle_groups @> ?", pq.StringArray{muscleGroup})
	}

	if equipment != "" {
		builder.db = builder.db.Where("equipments @> ?", pq.StringArray{equipment})
	}

	paginationInfo, err := builder.GetPaginationInfo(&ExerciseTemplate{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get pagination info for exercise templates",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	if err := builder.
		Paginate(page, pageSize).
		db.
		Order("name_en ASC").
		Find(&dbTemplates).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get paginated exercise templates",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	templates := toExerciseTemplates(dbTemplates)
	return templates, paginationInfo.TotalItems, nil
}

func (repo *GormExerciseTemplateRepository) GetPaginatedAdmin(
	ctx context.Context,
	page, pageSize int,
	search, muscleGroup, equipment string) ([]entities.ExerciseTemplate, int64, error) {

	var dbTemplates []ExerciseTemplate

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	isDeleted := false
	builder.IsDeleted(&isDeleted, "")

	builder.db = builder.db.Where("created_by IS NULL")

	if search != "" {
		searchPattern := "%" + search + "%"
		builder.db = builder.db.Where(
			"name_en ILIKE ? OR description_en ILIKE ? OR name_hr ILIKE ? OR description_hr ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	if muscleGroup != "" {
		builder.db = builder.db.Where("primary_muscle_groups @> ?", pq.StringArray{muscleGroup})
	}

	if equipment != "" {
		builder.db = builder.db.Where("equipments @> ?", pq.StringArray{equipment})
	}

	paginationInfo, err := builder.GetPaginationInfo(&ExerciseTemplate{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get admin pagination info for exercise templates",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	if err := builder.
		Paginate(page, pageSize).
		db.
		Order("name_en ASC").
		Find(&dbTemplates).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get admin paginated exercise templates",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	templates := toExerciseTemplates(dbTemplates)
	return templates, paginationInfo.TotalItems, nil
}

func (repo *GormExerciseTemplateRepository) FindByNamesEn(ctx context.Context, names []string, userId uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	if len(names) == 0 {
		return map[string]*entities.ExerciseTemplate{}, nil
	}

	lower := make(pq.StringArray, len(names))
	for i, n := range names {
		lower[i] = strings.ToLower(n)
	}

	var dbTemplates []ExerciseTemplate
	if err := repo.db.WithContext(ctx).
		Where("(created_by IS NULL OR created_by = ?) AND (LOWER(name_en) = ANY(?) OR LOWER(name_hr) = ANY(?)) AND deleted_at IS NULL", userId, lower, lower).
		Find(&dbTemplates).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to find exercise templates by name",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}

	result := make(map[string]*entities.ExerciseTemplate, len(dbTemplates)*2)
	for i := range dbTemplates {
		t := toExerciseTemplate(&dbTemplates[i])
		result[strings.ToLower(t.NameEn)] = t
		result[strings.ToLower(t.NameHr)] = t
	}
	return result, nil
}

func (repo *GormExerciseTemplateRepository) FindByIds(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
	}

	var dbTemplates []ExerciseTemplate
	if err := repo.db.WithContext(ctx).
		Where("id = ANY(?) AND deleted_at IS NULL", pq.Array(ids)).
		Find(&dbTemplates).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to find exercise templates by ids", zap.Error(err))
		return nil, err
	}

	result := make(map[uuid.UUID]*entities.ExerciseTemplate, len(dbTemplates))
	for i := range dbTemplates {
		t := toExerciseTemplate(&dbTemplates[i])
		result[t.Id] = t
	}
	return result, nil
}
