package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gormPaymentRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewPaymentRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.PaymentRepository {
	return &gormPaymentRepository{db: db, logger: logger}
}

func (r *gormPaymentRepository) Create(ctx context.Context, payment *entities.Payment) error {
	dbModel := toDBPayment(payment)

	if err := r.db.WithContext(ctx).Create(dbModel).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create payment",
			zap.String("user_id", payment.UserID.String()),
			zap.String("stripe_payment_id", payment.StripePaymentID),
			zap.Error(err))
		return fmt.Errorf("failed to create payment: %w", err)
	}

	payment.ID = dbModel.ID
	return nil
}

func (r *gormPaymentRepository) Upsert(ctx context.Context, payment *entities.Payment) error {
	dbModel := toDBPayment(payment)

	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "stripe_payment_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"amount",
				"currency",
				"status",
				"description",
				"updated_at",
			}),
		}).
		Create(dbModel).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to upsert payment",
			zap.String("user_id", payment.UserID.String()),
			zap.String("stripe_payment_id", payment.StripePaymentID),
			zap.Error(err))
		return fmt.Errorf("failed to upsert payment: %w", err)
	}

	payment.ID = dbModel.ID
	return nil
}

func (r *gormPaymentRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Payment, error) {
	var dbModel PaymentDBModel

	err := r.db.
		WithContext(ctx).
		Where("id = ?", id).
		First(&dbModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("payment not found")
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get payment",
			zap.String("payment_id", id.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return toEntityPayment(&dbModel), nil
}

func (r *gormPaymentRepository) GetByStripePaymentID(ctx context.Context, stripePaymentID string) (*entities.Payment, error) {
	var dbModel PaymentDBModel

	err := r.db.WithContext(ctx).Where("stripe_payment_id = ?", stripePaymentID).First(&dbModel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("payment not found for stripe payment ID")
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get payment by stripe ID",
			zap.String("stripe_payment_id", stripePaymentID),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get payment by stripe ID: %w", err)
	}

	return toEntityPayment(&dbModel), nil
}

func (r *gormPaymentRepository) GetByUserID(ctx context.Context, userID string) ([]*entities.Payment, error) {
	var dbModels []PaymentDBModel

	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&dbModels).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get payments by user ID",
			zap.String("user_id", userID),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get payments by user ID: %w", err)
	}

	payments := make([]*entities.Payment, len(dbModels))
	for i := range dbModels {
		payments[i] = toEntityPayment(&dbModels[i])
	}

	return payments, nil
}

func (r *gormPaymentRepository) Update(ctx context.Context, payment *entities.Payment) error {
	dbModel := toDBPayment(payment)

	result := r.db.WithContext(ctx).Model(&PaymentDBModel{}).Where("id = ?", payment.ID).Updates(dbModel)
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to update payment",
			zap.String("payment_id", payment.ID.String()),
			zap.String("stripe_payment_id", payment.StripePaymentID),
			zap.Error(result.Error))
		return fmt.Errorf("failed to update payment: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("payment not found for update")
	}

	return nil
}

func (r *gormPaymentRepository) GetQueuePaginated(ctx context.Context, page, pageSize int, statuses []string, search string, from, to *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	q := r.db.WithContext(ctx).
		Table("payment.payments p").
		Joins("JOIN public.accounts a ON a.id = p.user_id").
		Joins("JOIN public.trainers t ON t.id = p.user_id").
		Where("p.status IN ?", statuses)

	if search != "" {
		like := "%" + search + "%"
		q = q.Where("a.email ILIKE ? OR (t.first_name || ' ' || t.last_name) ILIKE ?", like, like)
	}
	if from != nil {
		q = q.Where("p.created_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("p.created_at <= ?", *to)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []repositories.PaymentQueueItem
	offset := (page - 1) * pageSize
	err := q.
		Select("p.id, p.user_id, p.stripe_payment_id, p.stripe_subscription_id, p.amount, p.currency, p.status, p.description, p.created_at, p.updated_at, a.email as trainer_email, t.first_name as trainer_first_name, t.last_name as trainer_last_name").
		Order("p.created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *gormPaymentRepository) GetQueueItemByID(ctx context.Context, id uuid.UUID) (*repositories.PaymentQueueItem, error) {
	var item repositories.PaymentQueueItem

	err := r.db.WithContext(ctx).
		Table("payment.payments p").
		Joins("JOIN public.accounts a ON a.id = p.user_id").
		Joins("JOIN public.trainers t ON t.id = p.user_id").
		Select("p.id, p.user_id, p.stripe_payment_id, p.stripe_subscription_id, p.amount, p.currency, p.status, p.description, p.created_at, p.updated_at, a.email as trainer_email, t.first_name as trainer_first_name, t.last_name as trainer_last_name").
		Where("p.id = ?", id).
		Scan(&item).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get payment queue item by ID",
			zap.String("payment_id", id.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	if item.ID == uuid.Nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrInvoiceNotFound, "invoice_not_found")
	}

	return &item, nil
}

func (r *gormPaymentRepository) GetByTrainerIDPaginated(ctx context.Context, trainerID uuid.UUID, page, pageSize int, statuses []string, from, to *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	q := r.db.WithContext(ctx).
		Table("payment.payments p").
		Joins("JOIN public.accounts a ON a.id = p.user_id").
		Joins("JOIN public.trainers t ON t.id = p.user_id").
		Where("p.user_id = ?", trainerID).
		Where("p.status IN ?", statuses)

	if from != nil {
		q = q.Where("p.created_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("p.created_at <= ?", *to)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []repositories.PaymentQueueItem
	offset := (page - 1) * pageSize
	err := q.
		Select("p.id, p.user_id, p.stripe_payment_id, p.stripe_subscription_id, p.amount, p.currency, p.status, p.description, p.created_at, p.updated_at, a.email as trainer_email, t.first_name as trainer_first_name, t.last_name as trainer_last_name").
		Order("p.created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *gormPaymentRepository) ListByStatus(ctx context.Context, status entities.PaymentStatus) ([]*entities.Payment, error) {
	var dbModels []PaymentDBModel

	err := r.db.WithContext(ctx).Where("status = ?", string(status)).Order("created_at DESC").Find(&dbModels).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to list payments by status",
			zap.String("status", string(status)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to list payments by status: %w", err)
	}

	payments := make([]*entities.Payment, len(dbModels))
	for i := range dbModels {
		payments[i] = toEntityPayment(&dbModels[i])
	}

	return payments, nil
}

func (r *gormPaymentRepository) GetLastSucceededByUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]time.Time, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	var rows []struct {
		UserID    uuid.UUID
		CreatedAt time.Time
	}

	err := r.db.WithContext(ctx).
		Table("payment.payments").
		Select("user_id, MAX(created_at) AS created_at").
		Where("user_id IN ? AND status = 'succeeded'", userIDs).
		Group("user_id").
		Scan(&rows).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get last succeeded payments by user IDs", zap.Error(err))
		return nil, fmt.Errorf("failed to get last succeeded payments: %w", err)
	}

	result := make(map[uuid.UUID]time.Time, len(rows))
	for _, row := range rows {
		result[row.UserID] = row.CreatedAt
	}
	return result, nil
}

func toDBPayment(payment *entities.Payment) *PaymentDBModel {
	return &PaymentDBModel{
		ID:                   payment.ID,
		UserID:               payment.UserID,
		StripePaymentID:      payment.StripePaymentID,
		StripeSubscriptionID: payment.StripeSubscriptionID,
		Amount:               payment.Amount,
		Currency:             payment.Currency,
		Status:               string(payment.Status),
		Description:          payment.Description,
		CreatedAt:            payment.CreatedAt,
		UpdatedAt:            payment.UpdatedAt,
	}
}

func toEntityPayment(dbModel *PaymentDBModel) *entities.Payment {
	return &entities.Payment{
		ID:                   dbModel.ID,
		UserID:               dbModel.UserID,
		StripePaymentID:      dbModel.StripePaymentID,
		StripeSubscriptionID: dbModel.StripeSubscriptionID,
		Amount:               dbModel.Amount,
		Currency:             dbModel.Currency,
		Status:               entities.PaymentStatus(dbModel.Status),
		Description:          dbModel.Description,
		CreatedAt:            dbModel.CreatedAt,
		UpdatedAt:            dbModel.UpdatedAt,
	}
}
