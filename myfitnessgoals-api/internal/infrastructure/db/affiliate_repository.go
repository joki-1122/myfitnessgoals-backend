package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type gormAffiliateRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewAffiliateRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.AffiliateRepository {
	return &gormAffiliateRepository{db: db, logger: logger}
}

func (r *gormAffiliateRepository) Create(ctx context.Context, affiliate *entities.TrainerAffiliate) error {
	model := toDBTrainerAffiliate(affiliate)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create affiliate", zap.String("trainer_id", affiliate.TrainerID.String()), zap.Error(err))
		return fmt.Errorf("failed to create affiliate: %w", err)
	}
	return nil
}

func (r *gormAffiliateRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.TrainerAffiliate, error) {
	var model TrainerAffiliateDBModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get affiliate by ID", zap.String("affiliate_id", id.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to get affiliate by ID: %w", err)
	}
	return toTrainerAffiliate(&model), nil
}

func (r *gormAffiliateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&TrainerAffiliateDBModel{})
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to delete affiliate", zap.String("affiliate_id", id.String()), zap.Error(result.Error))
		return fmt.Errorf("failed to delete affiliate: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("affiliate not found for delete")
	}
	return nil
}

func (r *gormAffiliateRepository) GetByTrainerID(ctx context.Context, trainerID uuid.UUID) (*entities.TrainerAffiliate, error) {
	var model TrainerAffiliateDBModel
	err := r.db.WithContext(ctx).Where("trainer_id = ?", trainerID).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get affiliate by trainer ID", zap.String("trainer_id", trainerID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to get affiliate by trainer ID: %w", err)
	}
	return toTrainerAffiliate(&model), nil
}

func (r *gormAffiliateRepository) GetByReferralCode(ctx context.Context, referralCode string) (*entities.TrainerAffiliate, error) {
	var model TrainerAffiliateDBModel
	code := strings.ToUpper(strings.TrimSpace(referralCode))
	err := r.db.WithContext(ctx).Where("referral_code = ?", code).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get affiliate by referral code", zap.String("referral_code", code), zap.Error(err))
		return nil, fmt.Errorf("failed to get affiliate by referral code: %w", err)
	}
	return toTrainerAffiliate(&model), nil
}

func (r *gormAffiliateRepository) ExistsByReferralCode(ctx context.Context, referralCode string) (bool, error) {
	var count int64
	code := strings.ToUpper(strings.TrimSpace(referralCode))
	if err := r.db.WithContext(ctx).Model(&TrainerAffiliateDBModel{}).Where("referral_code = ?", code).Count(&count).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to check affiliate referral code", zap.String("referral_code", code), zap.Error(err))
		return false, fmt.Errorf("failed to check affiliate referral code: %w", err)
	}
	return count > 0, nil
}

func (r *gormAffiliateRepository) Update(ctx context.Context, affiliate *entities.TrainerAffiliate) error {
	model := toDBTrainerAffiliate(affiliate)
	result := r.db.WithContext(ctx).
		Model(&TrainerAffiliateDBModel{}).
		Where("id = ?", affiliate.ID).
		Select(
			"trainer_id",
			"account_id",
			"referral_code",
			"is_active",
			"status",
			"commission_percentage",
			"contract_terms",
			"invited_by_admin_email",
			"invited_at",
			"contract_accepted_at",
			"rejected_at",
			"enrolled_at",
			"created_at",
			"updated_at",
		).
		Updates(model)
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to update affiliate", zap.String("affiliate_id", affiliate.ID.String()), zap.Error(result.Error))
		return fmt.Errorf("failed to update affiliate: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("affiliate not found for update")
	}
	return nil
}

func (r *gormAffiliateRepository) GetAdminPaginated(ctx context.Context, page, pageSize int, search, status string) ([]repositories.AdminAffiliateInviteItem, int64, error) {
	type row struct {
		TrainerAffiliateDBModel
		FirstName string
		LastName  string
		Email     string
	}

	query := r.db.WithContext(ctx).
		Table("trainer_affiliates ta").
		Joins("JOIN trainers t ON t.id = ta.trainer_id").
		Joins("JOIN accounts a ON a.id = ta.account_id")

	switch status {
	case "pending":
		query = query.Where("ta.status = ?", string(entities.TrainerAffiliateStatusPending))
	case "active":
		query = query.Where("ta.status = ?", string(entities.TrainerAffiliateStatusActive))
	case "rejected":
		query = query.Where("ta.status = ?", string(entities.TrainerAffiliateStatusRejected))
	}

	trimmedSearch := strings.TrimSpace(search)
	if trimmedSearch != "" {
		like := "%" + strings.ToLower(trimmedSearch) + "%"
		query = query.Where(
			"LOWER(t.first_name || ' ' || t.last_name) LIKE ? OR LOWER(a.email) LIKE ? OR LOWER(ta.referral_code) LIKE ?",
			like,
			like,
			like,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count admin affiliate invites", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to count affiliate invites: %w", err)
	}

	var rows []row
	offset := (page - 1) * pageSize
	err := query.
		Select("ta.*, t.first_name, t.last_name, a.email").
		Order("ta.updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&rows).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to list admin affiliate invites", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to list affiliate invites: %w", err)
	}

	items := make([]repositories.AdminAffiliateInviteItem, 0, len(rows))
	for i := range rows {
		items = append(items, repositories.AdminAffiliateInviteItem{
			Affiliate:    *toTrainerAffiliate(&rows[i].TrainerAffiliateDBModel),
			TrainerName:  strings.TrimSpace(rows[i].FirstName + " " + rows[i].LastName),
			TrainerEmail: rows[i].Email,
		})
	}

	return items, total, nil
}

type gormReferralRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewReferralRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.ReferralRepository {
	return &gormReferralRepository{db: db, logger: logger}
}

func (r *gormReferralRepository) Create(ctx context.Context, referral *entities.TrainerReferral) error {
	model := toDBTrainerReferral(referral)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create referral", zap.String("referred_trainer_id", referral.ReferredTrainerID.String()), zap.Error(err))
		return fmt.Errorf("failed to create referral: %w", err)
	}
	return nil
}

func (r *gormReferralRepository) GetActiveTrialByTrainerID(ctx context.Context, trainerID uuid.UUID, now time.Time) (*entities.TrainerReferral, error) {
	var model TrainerReferralDBModel
	err := r.db.WithContext(ctx).
		Where("referred_trainer_id = ? AND status = ? AND trial_ends_at > ?", trainerID, string(entities.TrainerReferralStatusTrial), now).
		Order("trial_started_at DESC").
		First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get active referral trial", zap.String("trainer_id", trainerID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to get active referral trial: %w", err)
	}
	return toTrainerReferral(&model), nil
}

func (r *gormReferralRepository) GetActiveTrialsByReferredTrainerIDs(ctx context.Context, trainerIDs []uuid.UUID, now time.Time) (map[uuid.UUID]*entities.TrainerReferral, error) {
	result := make(map[uuid.UUID]*entities.TrainerReferral, len(trainerIDs))
	if len(trainerIDs) == 0 {
		return result, nil
	}

	var models []TrainerReferralDBModel
	err := r.db.WithContext(ctx).
		Where("referred_trainer_id IN ? AND status = ? AND trial_ends_at > ?", trainerIDs, string(entities.TrainerReferralStatusTrial), now).
		Order("trial_started_at DESC").
		Find(&models).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to batch load active referral trials", zap.Int("trainer_count", len(trainerIDs)), zap.Error(err))
		return nil, fmt.Errorf("failed to batch load active referral trials: %w", err)
	}

	for i := range models {
		ref := toTrainerReferral(&models[i])
		if _, ok := result[ref.ReferredTrainerID]; !ok {
			result[ref.ReferredTrainerID] = ref
		}
	}
	return result, nil
}

func (r *gormReferralRepository) GetLatestUnconvertedByReferredTrainerID(ctx context.Context, trainerID uuid.UUID) (*entities.TrainerReferral, error) {
	var model TrainerReferralDBModel
	err := r.db.WithContext(ctx).
		Where("referred_trainer_id = ? AND status IN ?", trainerID, []string{string(entities.TrainerReferralStatusTrial), string(entities.TrainerReferralStatusExpired)}).
		Order("trial_started_at DESC").
		First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get latest unconverted referral", zap.String("trainer_id", trainerID.String()), zap.Error(err))
		return nil, fmt.Errorf("failed to get latest unconverted referral: %w", err)
	}
	return toTrainerReferral(&model), nil
}

func (r *gormReferralRepository) MarkConverted(ctx context.Context, referralID uuid.UUID, stripeSubscriptionID string, convertedAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&TrainerReferralDBModel{}).
		Where("id = ?", referralID).
		Updates(map[string]any{
			"status":                 string(entities.TrainerReferralStatusConverted),
			"converted_at":           convertedAt,
			"expired_at":             nil,
			"stripe_subscription_id": stripeSubscriptionID,
			"updated_at":             convertedAt,
		})
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to mark referral converted", zap.String("referral_id", referralID.String()), zap.Error(result.Error))
		return fmt.Errorf("failed to mark referral converted: %w", result.Error)
	}
	return nil
}

func (r *gormReferralRepository) MarkExpired(ctx context.Context, referralID uuid.UUID, expiredAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&TrainerReferralDBModel{}).
		Where("id = ? AND status = ?", referralID, string(entities.TrainerReferralStatusTrial)).
		Updates(map[string]any{
			"status":     string(entities.TrainerReferralStatusExpired),
			"expired_at": expiredAt,
			"updated_at": expiredAt,
		})
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to mark referral expired", zap.String("referral_id", referralID.String()), zap.Error(result.Error))
		return fmt.Errorf("failed to mark referral expired: %w", result.Error)
	}
	return nil
}

func (r *gormReferralRepository) ExpireOverdueByAffiliateTrainerID(ctx context.Context, affiliateTrainerID uuid.UUID, now time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&TrainerReferralDBModel{}).
		Where("affiliate_trainer_id = ? AND status = ? AND trial_ends_at <= ?", affiliateTrainerID, string(entities.TrainerReferralStatusTrial), now).
		Updates(map[string]any{
			"status":     string(entities.TrainerReferralStatusExpired),
			"expired_at": now,
			"updated_at": now,
		})
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to expire overdue referrals", zap.String("affiliate_trainer_id", affiliateTrainerID.String()), zap.Error(result.Error))
		return 0, fmt.Errorf("failed to expire overdue referrals: %w", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *gormReferralRepository) GetByAffiliateTrainerIDPaginated(ctx context.Context, affiliateTrainerID uuid.UUID, page, pageSize int) ([]repositories.ReferralHistoryItem, int64, error) {
	type row struct {
		TrainerReferralDBModel
		FirstName string
		LastName  string
	}

	var total int64
	if err := r.db.WithContext(ctx).Model(&TrainerReferralDBModel{}).Where("affiliate_trainer_id = ?", affiliateTrainerID).Count(&total).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count referrals", zap.String("affiliate_trainer_id", affiliateTrainerID.String()), zap.Error(err))
		return nil, 0, fmt.Errorf("failed to count referrals: %w", err)
	}

	var rows []row
	offset := (page - 1) * pageSize
	err := r.db.WithContext(ctx).
		Table("trainer_referrals tr").
		Select("tr.*, t.first_name, t.last_name").
		Joins("JOIN trainers t ON t.id = tr.referred_trainer_id").
		Where("tr.affiliate_trainer_id = ?", affiliateTrainerID).
		Order("tr.trial_started_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&rows).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to list referrals", zap.String("affiliate_trainer_id", affiliateTrainerID.String()), zap.Error(err))
		return nil, 0, fmt.Errorf("failed to list referrals: %w", err)
	}

	items := make([]repositories.ReferralHistoryItem, 0, len(rows))
	for i := range rows {
		items = append(items, repositories.ReferralHistoryItem{
			Referral:            *toTrainerReferral(&rows[i].TrainerReferralDBModel),
			ReferredTrainerName: strings.TrimSpace(rows[i].FirstName + " " + rows[i].LastName),
		})
	}

	return items, total, nil
}

func (r *gormReferralRepository) GetSummaryByAffiliateTrainerID(ctx context.Context, affiliateTrainerID uuid.UUID) (repositories.ReferralSummary, error) {
	var summary repositories.ReferralSummary
	err := r.db.WithContext(ctx).
		Table("trainer_referrals").
		Select(`
			COUNT(*) FILTER (WHERE status = 'trial') AS trial_count,
			COUNT(*) FILTER (WHERE status = 'converted') AS converted_count,
			COUNT(*) FILTER (WHERE status = 'expired') AS expired_count
		`).
		Where("affiliate_trainer_id = ?", affiliateTrainerID).
		Scan(&summary).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get referral summary", zap.String("affiliate_trainer_id", affiliateTrainerID.String()), zap.Error(err))
		return repositories.ReferralSummary{}, fmt.Errorf("failed to get referral summary: %w", err)
	}
	return summary, nil
}
