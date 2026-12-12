package db

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type GormAdminActionRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewAdminActionRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.AdminActionRepository {
	return &GormAdminActionRepository{db: db, logger: logger}
}

func (r *GormAdminActionRepository) Create(ctx context.Context, action *entities.AdminAction) error {
	dbAction := &AdminAction{
		Id:         action.Id,
		AdminEmail: action.AdminEmail,
		ActionType: action.ActionType,
		TargetId:   action.TargetId,
		TargetType: action.TargetType,
		Metadata:   action.Metadata,
		CreatedAt:  action.CreatedAt,
	}

	if err := r.db.WithContext(ctx).Create(dbAction).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create admin action",
			zap.String("action_type", action.ActionType),
			zap.String("admin_email", action.AdminEmail),
			zap.Error(err))
		return err
	}

	return nil
}

func (r *GormAdminActionRepository) GetPaginated(ctx context.Context, page, pageSize int) ([]entities.AdminAction, int64, error) {
	var dbActions []AdminAction
	var total int64

	if err := r.db.WithContext(ctx).Model(&AdminAction{}).Count(&total).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count admin actions", zap.Error(err))
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&dbActions).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get paginated admin actions",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	actions := make([]entities.AdminAction, 0, len(dbActions))
	for _, a := range dbActions {
		actions = append(actions, entities.AdminAction{
			Id:         a.Id,
			AdminEmail: a.AdminEmail,
			ActionType: a.ActionType,
			TargetId:   a.TargetId,
			TargetType: a.TargetType,
			Metadata:   a.Metadata,
			CreatedAt:  a.CreatedAt,
		})
	}

	return actions, total, nil
}
