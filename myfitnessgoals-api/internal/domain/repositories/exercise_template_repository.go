package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ExerciseTemplateRepository interface {
	CreateTemplate(ctx context.Context, template *entities.ExerciseTemplate) error
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, error)
	GetTemplate(ctx context.Context, id uuid.UUID) (*entities.ExerciseTemplate, error)
	FindByNamesEn(ctx context.Context, names []string, userId uuid.UUID) (map[string]*entities.ExerciseTemplate, error)
	FindByIds(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error)
	UpdateTemplate(ctx context.Context, template *entities.ExerciseTemplate) error
	UpdateTemplateImage(ctx context.Context, id uuid.UUID, imageUrl string) error
	DeleteTemplate(ctx context.Context, id uuid.UUID) error
	GetPaginated(ctx context.Context, page, pageSize int, search, muscleGroup, equipment string, mine *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, int64, error)
	GetPaginatedAdmin(ctx context.Context, page, pageSize int, search, muscleGroup, equipment string) ([]entities.ExerciseTemplate, int64, error)
}
