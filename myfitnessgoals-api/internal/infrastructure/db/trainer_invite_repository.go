package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type TrainerInviteDBModel struct {
	TrainerId      uuid.UUID `gorm:"primaryKey;type:uuid;not null"`
	Code           string    `gorm:"size:16;not null;uniqueIndex"`
	ContractMonths int       `gorm:"not null;default:1"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (TrainerInviteDBModel) TableName() string { return "trainer_invites" }

type TrainerInviteSignupDBModel struct {
	Id         uuid.UUID  `gorm:"primaryKey;type:uuid;not null"`
	TrainerId  uuid.UUID  `gorm:"type:uuid;not null"`
	ClientId   uuid.UUID  `gorm:"type:uuid;not null"`
	ContractId *uuid.UUID `gorm:"type:uuid"`
	Code       string     `gorm:"size:16;not null"`
	Source     string     `gorm:"size:20;not null"`
	CreatedAt  time.Time
}

func (TrainerInviteSignupDBModel) TableName() string { return "trainer_invite_signups" }

type gormTrainerInviteRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewTrainerInviteRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.TrainerInviteRepository {
	return &gormTrainerInviteRepository{db: db, logger: logger}
}

func (r *gormTrainerInviteRepository) GetByTrainerId(ctx context.Context, trainerId uuid.UUID) (*entities.TrainerInvite, error) {
	return r.first(ctx, "trainer_id = ?", trainerId)
}

type TrainerInviteAliasDBModel struct {
	Code      string    `gorm:"primaryKey;size:16;not null"`
	TrainerId uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt time.Time
}

func (TrainerInviteAliasDBModel) TableName() string { return "trainer_invite_aliases" }

func (r *gormTrainerInviteRepository) GetByCode(ctx context.Context, code string) (*entities.TrainerInvite, error) {
	invite, err := r.first(ctx, "code = ?", code)
	if err != nil || invite != nil {
		return invite, err
	}
	// A previous code (#371) still leads to the same trainer.
	return r.first(ctx, "trainer_id = (SELECT trainer_id FROM trainer_invite_aliases WHERE code = ?)", code)
}

func (r *gormTrainerInviteRepository) ChangeCode(ctx context.Context, invite *entities.TrainerInvite, previousCode string) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Going back to one of the trainer's own previous codes.
		if err := tx.Where("code = ? AND trainer_id = ?", invite.Code, invite.TrainerId).
			Delete(&TrainerInviteAliasDBModel{}).Error; err != nil {
			return err
		}
		// The new code must not be another trainer's previous code.
		var taken int64
		if err := tx.Model(&TrainerInviteAliasDBModel{}).Where("code = ?", invite.Code).Count(&taken).Error; err != nil {
			return err
		}
		if taken > 0 {
			return repositories.ErrInviteCodeTaken
		}
		if err := tx.Model(&TrainerInviteDBModel{}).
			Where("trainer_id = ?", invite.TrainerId).
			Updates(map[string]interface{}{"code": invite.Code, "updated_at": invite.UpdatedAt}).Error; err != nil {
			return err
		}
		if previousCode != "" && previousCode != invite.Code {
			if err := tx.Create(&TrainerInviteAliasDBModel{
				Code:      previousCode,
				TrainerId: invite.TrainerId,
				CreatedAt: invite.UpdatedAt,
			}).Error; err != nil {
				return err
			}
		}
		// Keep only the newest aliases.
		return tx.Exec(`DELETE FROM trainer_invite_aliases
			WHERE trainer_id = ? AND code NOT IN (
				SELECT code FROM trainer_invite_aliases WHERE trainer_id = ?
				ORDER BY created_at DESC, code LIMIT ?)`,
			invite.TrainerId, invite.TrainerId, entities.MaxInviteCodeAliases).Error
	})
	if err != nil {
		// Callers check for a unique violation; the wrapped error keeps the message.
		return fmt.Errorf("failed to change trainer invite code: %w", err)
	}
	return nil
}

func (r *gormTrainerInviteRepository) first(ctx context.Context, query string, arg interface{}) (*entities.TrainerInvite, error) {
	var model TrainerInviteDBModel
	err := r.db.WithContext(ctx).Where(query, arg).First(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get trainer invite", zap.Error(err))
		return nil, fmt.Errorf("failed to get trainer invite: %w", err)
	}
	return toTrainerInvite(&model), nil
}

func (r *gormTrainerInviteRepository) Create(ctx context.Context, invite *entities.TrainerInvite) error {
	// Callers retry on a unique violation (code clash or concurrent create);
	// the wrapped error keeps the database message they check for.
	if err := r.db.WithContext(ctx).Create(toDBTrainerInvite(invite)).Error; err != nil {
		return fmt.Errorf("failed to create trainer invite: %w", err)
	}
	return nil
}

func (r *gormTrainerInviteRepository) Update(ctx context.Context, invite *entities.TrainerInvite) error {
	err := r.db.WithContext(ctx).Model(&TrainerInviteDBModel{}).
		Where("trainer_id = ?", invite.TrainerId).
		Updates(map[string]interface{}{
			"contract_months": invite.ContractMonths,
			"updated_at":      invite.UpdatedAt,
		}).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to update trainer invite",
			zap.String("trainer_id", invite.TrainerId.String()), zap.Error(err))
		return fmt.Errorf("failed to update trainer invite: %w", err)
	}
	return nil
}

func (r *gormTrainerInviteRepository) CreateSignup(ctx context.Context, signup *entities.TrainerInviteSignup) error {
	model := &TrainerInviteSignupDBModel{
		Id:         signup.Id,
		TrainerId:  signup.TrainerId,
		ClientId:   signup.ClientId,
		ContractId: signup.ContractId,
		Code:       signup.Code,
		Source:     signup.Source,
		CreatedAt:  signup.CreatedAt,
	}
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to record invite signup",
			zap.String("trainer_id", signup.TrainerId.String()), zap.Error(err))
		return fmt.Errorf("failed to record invite signup: %w", err)
	}
	return nil
}

func (r *gormTrainerInviteRepository) CountSignups(ctx context.Context, trainerId uuid.UUID) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&TrainerInviteSignupDBModel{}).
		Where("trainer_id = ?", trainerId).
		Count(&count).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to count invite signups",
			zap.String("trainer_id", trainerId.String()), zap.Error(err))
		return 0, fmt.Errorf("failed to count invite signups: %w", err)
	}
	return int(count), nil
}

func toTrainerInvite(model *TrainerInviteDBModel) *entities.TrainerInvite {
	return &entities.TrainerInvite{
		TrainerId:      model.TrainerId,
		Code:           model.Code,
		ContractMonths: model.ContractMonths,
		CreatedAt:      model.CreatedAt,
		UpdatedAt:      model.UpdatedAt,
	}
}

func toDBTrainerInvite(invite *entities.TrainerInvite) *TrainerInviteDBModel {
	return &TrainerInviteDBModel{
		TrainerId:      invite.TrainerId,
		Code:           invite.Code,
		ContractMonths: invite.ContractMonths,
		CreatedAt:      invite.CreatedAt,
		UpdatedAt:      invite.UpdatedAt,
	}
}
