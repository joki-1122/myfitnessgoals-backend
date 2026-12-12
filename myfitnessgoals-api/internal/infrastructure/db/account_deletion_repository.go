package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

type GormAccountDeletionRepository struct {
	db *gorm.DB
}

func NewAccountDeletionRepository(db *gorm.DB) repositories.AccountDeletionRepository {
	return &GormAccountDeletionRepository{db: db}
}

func (r *GormAccountDeletionRepository) Create(ctx context.Context, record *entities.AccountDeletionRecord) error {
	m := AccountDeletionRecord{
		ID:           record.ID,
		AccountID:    record.AccountID,
		AccountType:  record.AccountType,
		EmailHash:    record.EmailHash,
		Status:       record.Status,
		FailedStep:   record.FailedStep,
		ErrorMessage: record.ErrorMessage,
		RequestedAt:  record.RequestedAt,
		CompletedAt:  record.CompletedAt,
		PurgeAfter:   record.PurgeAfter,
	}
	return r.db.WithContext(ctx).Create(&m).Error
}

func (r *GormAccountDeletionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status, failedStep, errorMsg string, completedAt *time.Time) error {
	return r.db.WithContext(ctx).
		Model(&AccountDeletionRecord{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        status,
			"failed_step":   failedStep,
			"error_message": errorMsg,
			"completed_at":  completedAt,
		}).Error
}

func (r *GormAccountDeletionRepository) GetPaginated(ctx context.Context, page, pageSize int, status, accountType, emailHash string, from, to *time.Time) ([]entities.AccountDeletionRecord, int64, error) {
	q := r.db.WithContext(ctx).Model(&AccountDeletionRecord{})

	if status != "" {
		q = q.Where("status = ?", status)
	}
	if accountType != "" {
		q = q.Where("account_type = ?", accountType)
	}
	if emailHash != "" {
		q = q.Where("email_hash = ?", emailHash)
	}
	if from != nil {
		q = q.Where("requested_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("requested_at <= ?", *to)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []AccountDeletionRecord
	offset := (page - 1) * pageSize
	if err := q.Order("requested_at DESC").Offset(offset).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	out := make([]entities.AccountDeletionRecord, len(rows))
	for i := range rows {
		out[i] = entities.AccountDeletionRecord{
			ID:           rows[i].ID,
			AccountID:    rows[i].AccountID,
			AccountType:  rows[i].AccountType,
			EmailHash:    rows[i].EmailHash,
			Status:       rows[i].Status,
			FailedStep:   rows[i].FailedStep,
			ErrorMessage: rows[i].ErrorMessage,
			RequestedAt:  rows[i].RequestedAt,
			CompletedAt:  rows[i].CompletedAt,
			PurgeAfter:   rows[i].PurgeAfter,
		}
	}

	return out, total, nil
}

func (r *GormAccountDeletionRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&AccountDeletionRecord{}).
		Where("status = ?", status).
		Count(&count).Error
	return count, err
}

func (r *GormAccountDeletionRepository) CountStaleInProgress(ctx context.Context, threshold time.Duration) (int64, error) {
	var count int64
	cutoff := time.Now().UTC().Add(-threshold)
	err := r.db.WithContext(ctx).
		Model(&AccountDeletionRecord{}).
		Where("status = ? AND requested_at < ?", entities.DeletionStatusInProgress, cutoff).
		Count(&count).Error
	return count, err
}

func (r *GormAccountDeletionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	// PostgreSQL does not support DELETE ... LIMIT directly.
	// Use a subquery to cap the batch size and avoid long table locks.
	result := r.db.WithContext(ctx).Exec(`
		DELETE FROM account_deletion_records
		WHERE id IN (
			SELECT id FROM account_deletion_records
			WHERE purge_after <= ?
			LIMIT 1000
		)`, time.Now().UTC())
	return result.RowsAffected, result.Error
}
