package db

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GormRetentionNotificationRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewRetentionNotificationRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.RetentionNotificationRepository {
	return &GormRetentionNotificationRepository{db: db, logger: logger}
}

func (repo *GormRetentionNotificationRepository) ListActiveTrainersForClient(ctx context.Context, clientId uuid.UUID) ([]repositories.ClientTrainerRow, error) {
	var rows []repositories.ClientTrainerRow
	if err := repo.db.WithContext(ctx).Raw(`
		SELECT DISTINCT tc.trainer_id, c.first_name AS client_first_name, c.last_name AS client_last_name
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		WHERE tc.client_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
	`, clientId).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list active trainers for client",
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return nil, err
	}
	return rows, nil
}

func (repo *GormRetentionNotificationRepository) ListRecentlyMissedSessions(ctx context.Context, now time.Time, lookbackDays int) ([]repositories.MissedSessionRow, error) {
	var rows []repositories.MissedSessionRow
	if err := repo.db.WithContext(ctx).Raw(`
		SELECT ss.id AS session_id, ss.client_id, ss.trainer_id,
		       c.first_name AS client_first_name, c.last_name AS client_last_name,
		       ss.scheduled_date
		FROM scheduled_sessions ss
		JOIN program_assignments pa ON pa.id = ss.assignment_id
		JOIN clients c ON c.id = ss.client_id
		WHERE ss.status = 'planned'
		  AND ss.deleted_at IS NULL
		  AND pa.status = 'active'
		  AND pa.deleted_at IS NULL
		  AND ss.scheduled_date <  (?::timestamptz AT TIME ZONE COALESCE(pa.client_timezone, 'UTC'))::date
		  AND ss.scheduled_date >= (?::timestamptz AT TIME ZONE COALESCE(pa.client_timezone, 'UTC'))::date - ?::int
		  -- Timezone-independent bounds (a day wider than any UTC offset) so
		  -- idx_scheduled_sessions_planned_date can narrow the scan.
		  AND ss.scheduled_date BETWEEN (?::timestamptz AT TIME ZONE 'UTC')::date - (?::int + 1)
		                            AND (?::timestamptz AT TIME ZONE 'UTC')::date + 1
		  AND EXISTS (
		      SELECT 1 FROM training_contracts tc
		      WHERE tc.client_id = ss.client_id
		        AND tc.trainer_id = ss.trainer_id
		        AND tc.contract_status = 'active'
		        AND tc.deleted_at IS NULL
		  )
		ORDER BY ss.trainer_id, ss.scheduled_date
	`, now, now, lookbackDays, now, lookbackDays, now).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list recently missed sessions",
			zap.Time("now", now),
			zap.Error(err))
		return nil, err
	}
	return rows, nil
}

func (repo *GormRetentionNotificationRepository) ListContractsEndingBetween(ctx context.Context, from, to time.Time) ([]repositories.EndingContractRow, error) {
	var rows []repositories.EndingContractRow
	if err := repo.db.WithContext(ctx).Raw(`
		SELECT tc.id AS contract_id, tc.client_id, tc.trainer_id, tc.end_date,
		       c.first_name AS client_first_name, c.last_name AS client_last_name,
		       t.first_name AS trainer_first_name, t.last_name AS trainer_last_name
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		JOIN trainers t ON t.id = tc.trainer_id
		WHERE tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		  AND tc.end_date >= ?
		  AND tc.end_date <  ?
		  AND NOT EXISTS (
		      SELECT 1 FROM training_contracts renewal
		      WHERE renewal.renewed_from_id = tc.id
		        AND renewal.contract_status IN ('pending', 'scheduled')
		        AND renewal.deleted_at IS NULL
		  )
		ORDER BY tc.end_date
	`, from, to).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list contracts ending soon",
			zap.Time("from", from),
			zap.Time("to", to),
			zap.Error(err))
		return nil, err
	}
	return rows, nil
}
