package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type GormActivityLogRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewActivityLogRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormActivityLogRepository {
	return &GormActivityLogRepository{db: db, logger: logger}
}

func (repo *GormActivityLogRepository) Create(ctx context.Context, log *entities.ActivityLog) error {
	dbLog := toDbActivityLog(log)
	if err := repo.db.WithContext(ctx).Create(&dbLog).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create activity log",
			zap.String("activity_id", log.Id.String()),
			zap.String("subject_user_id", log.SubjectUserId.String()),
			zap.String("resource_type", string(log.ResourceType)),
			zap.Error(err))
		return err
	}
	return nil
}

// ListByClient returns one keyset-paginated page of a client's activity, newest
// first. It rides the (subject_user_id, created_at DESC, id DESC) index.
func (repo *GormActivityLogRepository) ListByClient(
	ctx context.Context,
	subjectUserId uuid.UUID,
	cursorCreatedAt *time.Time,
	cursorId *uuid.UUID,
	limit int,
) ([]entities.ActivityLog, error) {
	if limit <= 0 {
		return []entities.ActivityLog{}, nil
	}

	q := repo.db.WithContext(ctx).
		Model(&ActivityLog{}).
		Where("subject_user_id = ?", subjectUserId)
	if cursorCreatedAt != nil && cursorId != nil {
		// Row-value comparison: strictly past the anchor in (created_at, id) DESC order.
		q = q.Where("(created_at, id) < (?, ?)", *cursorCreatedAt, *cursorId)
	}

	var dbLogs []ActivityLog
	if err := q.
		Order("created_at DESC").
		Order("id DESC").
		Limit(limit).
		Find(&dbLogs).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list activity logs",
			zap.String("subject_user_id", subjectUserId.String()),
			zap.Int("limit", limit),
			zap.Error(err))
		return nil, err
	}

	return toActivityLogs(dbLogs), nil
}

// adminActivityScan is the flat row the admin join query scans into. Names are
// composed in SQL via COALESCE across the trainers/clients profile tables (a
// user id belongs to exactly one of them); email comes from accounts.
type adminActivityScan struct {
	Id              uuid.UUID
	SubjectId       uuid.UUID
	SubjectName     string
	SubjectEmail    string
	SubjectPhotoUrl *string
	ActorId         uuid.UUID
	ActorType       string
	ActorName       string
	ActorEmail      string
	ActorPhotoUrl   *string
	Action          string
	ResourceType    string
	ResourceId      uuid.UUID
	Summary         string
	CreatedAt       time.Time
}

// ListForAdmin returns one offset-paginated page of activity across all users,
// newest first, with initiator/affected display names resolved. It rides
// idx_activity_logs_created (default), idx_activity_logs_actor_created (actor
// filter) or idx_activity_logs_subject_created (subject filter); low-cardinality
// action/resource_type filters apply as residual predicates on top.
func (repo *GormActivityLogRepository) ListForAdmin(
	ctx context.Context,
	filter repositories.AdminActivityFilter,
	page, pageSize int,
) ([]repositories.AdminActivityRow, int64, error) {
	base := repo.db.WithContext(ctx).
		Table("activity_logs AS al").
		Joins("LEFT JOIN accounts actor_acc ON actor_acc.id = al.actor_id").
		Joins("LEFT JOIN trainers actor_tr ON actor_tr.id = al.actor_id").
		Joins("LEFT JOIN clients actor_cl ON actor_cl.id = al.actor_id").
		Joins("LEFT JOIN accounts subj_acc ON subj_acc.id = al.subject_user_id").
		Joins("LEFT JOIN trainers subj_tr ON subj_tr.id = al.subject_user_id").
		Joins("LEFT JOIN clients subj_cl ON subj_cl.id = al.subject_user_id").
		// profile_image is a singleton asset per account (enforced on write), so a
		// plain join can't fan out the activity rows.
		Joins("LEFT JOIN account_assets actor_img ON actor_img.account_id = al.actor_id AND actor_img.type = 'profile_image'").
		Joins("LEFT JOIN account_assets subj_img ON subj_img.account_id = al.subject_user_id AND subj_img.type = 'profile_image'")

	if filter.ActorId != nil {
		base = base.Where("al.actor_id = ?", *filter.ActorId)
	}
	if filter.SubjectId != nil {
		base = base.Where("al.subject_user_id = ?", *filter.SubjectId)
	}
	if filter.Action != "" {
		base = base.Where("al.action = ?", filter.Action)
	}
	if filter.ResourceType != "" {
		base = base.Where("al.resource_type = ?", filter.ResourceType)
	}
	if filter.From != nil {
		base = base.Where("al.created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		base = base.Where("al.created_at < ?", *filter.To)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count admin activity rows", zap.Error(err))
		return nil, 0, err
	}
	if total == 0 {
		return []repositories.AdminActivityRow{}, 0, nil
	}

	// COALESCE picks the profile that exists for each id; NULLIF collapses the
	// "' '" left over when a profile row is missing (deleted account) to NULL,
	// which COALESCE then resolves to ''.
	const actorName = "NULLIF(TRIM(COALESCE(actor_tr.first_name, actor_cl.first_name, '') || ' ' || COALESCE(actor_tr.last_name, actor_cl.last_name, '')), '')"
	const subjName = "NULLIF(TRIM(COALESCE(subj_tr.first_name, subj_cl.first_name, '') || ' ' || COALESCE(subj_tr.last_name, subj_cl.last_name, '')), '')"

	var scans []adminActivityScan
	if err := base.
		Select(`al.id AS id,
			al.subject_user_id AS subject_id,
			COALESCE(` + subjName + `, '') AS subject_name,
			COALESCE(subj_acc.email, '') AS subject_email,
			subj_img.url AS subject_photo_url,
			al.actor_id AS actor_id,
			al.actor_type AS actor_type,
			COALESCE(` + actorName + `, '') AS actor_name,
			COALESCE(actor_acc.email, '') AS actor_email,
			actor_img.url AS actor_photo_url,
			al.action AS action,
			al.resource_type AS resource_type,
			al.resource_id AS resource_id,
			al.summary AS summary,
			al.created_at AS created_at`).
		Order("al.created_at DESC").
		Order("al.id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&scans).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list admin activity rows",
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	rows := make([]repositories.AdminActivityRow, 0, len(scans))
	for i := range scans {
		s := &scans[i]
		rows = append(rows, repositories.AdminActivityRow{
			Id:              s.Id,
			SubjectId:       s.SubjectId,
			SubjectName:     s.SubjectName,
			SubjectEmail:    s.SubjectEmail,
			SubjectPhotoUrl: s.SubjectPhotoUrl,
			ActorId:         s.ActorId,
			ActorType:       s.ActorType,
			ActorName:       s.ActorName,
			ActorEmail:      s.ActorEmail,
			ActorPhotoUrl:   s.ActorPhotoUrl,
			Action:          s.Action,
			ResourceType:    s.ResourceType,
			ResourceId:      s.ResourceId,
			Summary:         s.Summary,
			CreatedAt:       s.CreatedAt,
		})
	}

	return rows, total, nil
}
