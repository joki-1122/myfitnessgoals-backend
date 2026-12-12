package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.AdminTrainerService = (*AdminTrainerService)(nil)

type AdminTrainerService struct {
	trainerRepo      repositories.TrainerRepository
	profileRepo      repositories.TrainerProfileRepository
	accountRepo      repositories.AccountRepository
	adminActionRepo  repositories.AdminActionRepository
	subscriptionRepo repositories.SubscriptionRepository
	paymentRepo      repositories.PaymentRepository
	deletionRepo     repositories.AccountDeletionRepository
	referralRepo     repositories.ReferralRepository
	notificationSvc  interfaces.NotificationService
	logger           logging.UnifiedLogger
}

type internalTrainerTouchRepository interface {
	TouchInternalTrainersUpdatedAt(ctx context.Context, updatedAt time.Time) error
}

type trainerSyncNotificationAccountRepository interface {
	GetActiveAccountIDs(ctx context.Context) (uuid.UUIDs, error)
}

func NewAdminTrainer(
	trainerRepo repositories.TrainerRepository,
	profileRepo repositories.TrainerProfileRepository,
	accountRepo repositories.AccountRepository,
	adminActionRepo repositories.AdminActionRepository,
	subscriptionRepo repositories.SubscriptionRepository,
	paymentRepo repositories.PaymentRepository,
	deletionRepo repositories.AccountDeletionRepository,
	referralRepo repositories.ReferralRepository,
	notificationSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.AdminTrainerService {
	return &AdminTrainerService{
		trainerRepo:      trainerRepo,
		profileRepo:      profileRepo,
		accountRepo:      accountRepo,
		adminActionRepo:  adminActionRepo,
		subscriptionRepo: subscriptionRepo,
		paymentRepo:      paymentRepo,
		deletionRepo:     deletionRepo,
		referralRepo:     referralRepo,
		notificationSvc:  notificationSvc,
		logger:           logger,
	}
}

func (s *AdminTrainerService) GetTrainersPaginated(ctx context.Context, page, pageSize int, search, verificationStatus, subscriptionFilter, sort string) (dtos.PaginatedResponse[dtos.AdminTrainerDto], error) {
	trainers, total, err := s.trainerRepo.GetPaginated(ctx, page, pageSize, search, verificationStatus, subscriptionFilter, true, sort)
	if err != nil {
		return dtos.PaginatedResponse[dtos.AdminTrainerDto]{}, err
	}

	ids := make([]uuid.UUID, len(trainers))
	for i := range trainers {
		ids[i] = trainers[i].Id
	}

	var (
		subs            []*entities.Subscription
		lastPayments    map[uuid.UUID]time.Time
		activeReferrals map[uuid.UUID]*entities.TrainerReferral
		profiles        map[uuid.UUID]*entities.TrainerProfile
	)

	now := time.Now().UTC()
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		subs, err = s.subscriptionRepo.GetLatestByUserIDs(gctx, ids)
		return err
	})
	g.Go(func() error {
		var err error
		lastPayments, err = s.paymentRepo.GetLastSucceededByUserIDs(gctx, ids)
		return err
	})
	g.Go(func() error {
		if s.referralRepo == nil {
			return nil
		}
		var err error
		activeReferrals, err = s.referralRepo.GetActiveTrialsByReferredTrainerIDs(gctx, ids, now)
		return err
	})
	g.Go(func() error {
		if s.profileRepo == nil {
			return nil
		}
		var err error
		profiles, err = s.profileRepo.GetByTrainerIds(gctx, ids)
		return err
	})
	if err := g.Wait(); err != nil {
		s.logger.ErrorContext(ctx, "Failed to batch load trainer subscription/payment data", zap.Error(err))
	}

	subMap := make(map[uuid.UUID]*entities.Subscription, len(subs))
	for _, sub := range subs {
		subMap[sub.UserID] = sub
	}

	items := make([]dtos.AdminTrainerDto, len(trainers))
	for i := range trainers {
		var lastPaymentAt *time.Time
		if t, ok := lastPayments[trainers[i].Id]; ok {
			lastPaymentAt = &t
		}
		items[i] = dtos.ToAdminTrainerDto(&trainers[i], subMap[trainers[i].Id], lastPaymentAt)

		if profile, ok := profiles[trainers[i].Id]; ok && profile != nil {
			items[i].IsVerified = profile.IsVerified
			items[i].IsFeatured = profile.IsFeatured
		}

		// If there is no active subscription but the trainer has an active trial
		// referral, surface plan=pro and a trialing status so the admin dashboard
		// reflects the affiliate referral trial state.
		if subMap[trainers[i].Id] == nil {
			if referral, ok := activeReferrals[trainers[i].Id]; ok && referral != nil {
				plan := "pro"
				status := "trialing"
				items[i].Plan = &plan
				items[i].SubscriptionStatus = &status
				trialEnd := referral.TrialEndsAt
				items[i].CurrentPeriodEnd = &trialEnd
			}
		}
	}

	return dtos.NewPaginatedResponse(items, page, pageSize, total), nil
}

func (s *AdminTrainerService) UpdateTrainerFreeAccess(ctx context.Context, cmd commands.UpdateTrainerFreeAccessCommand) error {
	s.logger.InfoContext(ctx, "Admin updating trainer free access",
		zap.String("trainer_id", cmd.TrainerID.String()),
		zap.Bool("has_free_access", cmd.HasFreeAccess),
		zap.String("admin_email", cmd.AdminEmail))

	trainer, err := s.trainerRepo.GetByTrainerId(ctx, cmd.TrainerID)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer_not_found")
	}

	if trainer.Account == nil {
		return apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "account_not_found")
	}
	account := trainer.Account

	prev := account.HasFreeAccess
	account.HasFreeAccess = cmd.HasFreeAccess
	account.UpdatedAt = time.Now().UTC()

	if err := s.accountRepo.Update(ctx, account); err != nil {
		return err
	}

	metadata := fmt.Sprintf(`{"old":%v,"new":%v}`, prev, cmd.HasFreeAccess)
	action := entities.NewAdminAction(
		cmd.AdminEmail,
		"update_trainer_free_access",
		cmd.TrainerID,
		"trainer",
		metadata,
	)

	if err := s.adminActionRepo.Create(ctx, action); err != nil {
		s.logger.ErrorContext(ctx, "Failed to log admin action",
			zap.String("trainer_id", cmd.TrainerID.String()),
			zap.Error(err))
	}

	if s.notificationSvc != nil {
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{account.Id}, SyncTrainers)
	}

	return nil
}

func (s *AdminTrainerService) UpdateTrainerInternal(ctx context.Context, cmd commands.UpdateTrainerInternalCommand) error {
	s.logger.InfoContext(ctx, "Admin updating trainer internal visibility",
		zap.String("trainer_id", cmd.TrainerID.String()),
		zap.Bool("is_internal", cmd.IsInternal),
		zap.String("admin_email", cmd.AdminEmail))

	trainer, err := s.trainerRepo.GetByTrainerId(ctx, cmd.TrainerID)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer_not_found")
	}

	prev := trainer.IsInternal
	trainer.SetInternal(cmd.IsInternal)

	if err := s.trainerRepo.Update(ctx, trainer); err != nil {
		return err
	}

	s.logTrainerBoolAction(ctx, cmd.AdminEmail, "update_trainer_internal_visibility", cmd.TrainerID, prev, cmd.IsInternal)
	s.broadcastTrainerSync(ctx, cmd.TrainerID, trainer.Account)

	return nil
}

func (s *AdminTrainerService) UpdateTrainerVerified(ctx context.Context, cmd commands.UpdateTrainerVerifiedCommand) error {
	s.logger.InfoContext(ctx, "Admin updating trainer verified status",
		zap.String("trainer_id", cmd.TrainerID.String()),
		zap.Bool("is_verified", cmd.IsVerified),
		zap.String("admin_email", cmd.AdminEmail))

	trainer, err := s.trainerRepo.GetByTrainerId(ctx, cmd.TrainerID)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer_not_found")
	}

	profile, err := s.getOrCreateProfile(ctx, trainer)
	if err != nil {
		return err
	}

	prev := profile.IsVerified
	profile.IsVerified = cmd.IsVerified
	profile.UpdatedAt = time.Now().UTC()

	// Bump the trainer row before persisting the flag. If the touch fails we abort
	// without writing the profile, so we never leave the flag set on a profile whose
	// trainer.updated_at didn't move — which would orphan the change from incremental
	// sync (the bug this PR fixes). A touch that succeeds but is followed by a failed
	// profile write only causes a harmless no-op re-sync of unchanged trainer data.
	if err := s.touchTrainerForSync(ctx, trainer); err != nil {
		return err
	}

	if err := s.profileRepo.Update(ctx, profile); err != nil {
		return err
	}

	s.logTrainerBoolAction(ctx, cmd.AdminEmail, "update_trainer_verified", cmd.TrainerID, prev, cmd.IsVerified)
	s.broadcastTrainerSync(ctx, cmd.TrainerID, trainer.Account)

	return nil
}

func (s *AdminTrainerService) UpdateTrainerFeatured(ctx context.Context, cmd commands.UpdateTrainerFeaturedCommand) error {
	s.logger.InfoContext(ctx, "Admin updating trainer featured status",
		zap.String("trainer_id", cmd.TrainerID.String()),
		zap.Bool("is_featured", cmd.IsFeatured),
		zap.String("admin_email", cmd.AdminEmail))

	trainer, err := s.trainerRepo.GetByTrainerId(ctx, cmd.TrainerID)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer_not_found")
	}

	profile, err := s.getOrCreateProfile(ctx, trainer)
	if err != nil {
		return err
	}

	prev := profile.IsFeatured
	profile.IsFeatured = cmd.IsFeatured
	profile.UpdatedAt = time.Now().UTC()

	// Bump the trainer row before persisting the flag — see UpdateTrainerVerified for
	// why the touch must precede the profile write.
	if err := s.touchTrainerForSync(ctx, trainer); err != nil {
		return err
	}

	if err := s.profileRepo.Update(ctx, profile); err != nil {
		return err
	}

	s.logTrainerBoolAction(ctx, cmd.AdminEmail, "update_trainer_featured", cmd.TrainerID, prev, cmd.IsFeatured)
	s.broadcastTrainerSync(ctx, cmd.TrainerID, trainer.Account)

	return nil
}

// logTrainerBoolAction records an admin action that toggled a boolean flag on a
// trainer, capturing the old and new values. Logging failures are non-fatal.
func (s *AdminTrainerService) logTrainerBoolAction(ctx context.Context, adminEmail, actionType string, trainerID uuid.UUID, prev, next bool) {
	metadata := fmt.Sprintf(`{"old":%v,"new":%v}`, prev, next)
	action := entities.NewAdminAction(adminEmail, actionType, trainerID, "trainer", metadata)
	if err := s.adminActionRepo.Create(ctx, action); err != nil {
		s.logger.ErrorContext(ctx, "Failed to log admin action",
			zap.String("trainer_id", trainerID.String()),
			zap.Error(err))
	}
}

// touchTrainerForSync bumps the trainer row's updated_at so a portfolio-only
// change (verified/featured) surfaces through incremental trainer sync, whose
// delta query is keyed on trainers.updated_at. Without this, the SilentSync push
// would fire but the changed trainer would be absent from the delta response.
func (s *AdminTrainerService) touchTrainerForSync(ctx context.Context, trainer *entities.Trainer) error {
	trainer.Touch()
	if err := s.trainerRepo.Update(ctx, trainer); err != nil {
		s.logger.ErrorContext(ctx, "Failed to bump trainer updated_at for sync propagation",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

// broadcastTrainerSync silently re-syncs trainer data to all active accounts so
// changes to public-facing trainer state propagate immediately. It falls back to
// the trainer's own account when the active-account list is unavailable.
func (s *AdminTrainerService) broadcastTrainerSync(ctx context.Context, trainerID uuid.UUID, fallbackAccount *entities.Account) {
	if s.notificationSvc == nil {
		return
	}
	accountIDs := uuid.UUIDs{}
	if accountRepo, ok := s.accountRepo.(trainerSyncNotificationAccountRepository); ok {
		ids, err := accountRepo.GetActiveAccountIDs(ctx)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to load trainer sync notification account IDs",
				zap.String("trainer_id", trainerID.String()),
				zap.Error(err))
		} else {
			accountIDs = ids
		}
	}
	if len(accountIDs) == 0 && fallbackAccount != nil {
		accountIDs = uuid.UUIDs{fallbackAccount.Id}
	}
	_ = s.notificationSvc.SilentSync(ctx, accountIDs, SyncTrainers)
}

// getOrCreateProfile returns the trainer's portfolio, lazily creating an empty,
// unpublished one if it does not exist yet. This lets admins verify or feature a
// trainer before the trainer has opened their portfolio editor; the created
// profile is identical to the one the portfolio editor would create on first
// visit, so nothing downstream sees a new shape. Only a genuine "not found" is
// treated as a create signal — other repository errors are returned as-is.
func (s *AdminTrainerService) getOrCreateProfile(ctx context.Context, trainer *entities.Trainer) (*entities.TrainerProfile, error) {
	profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id)
	if err == nil {
		return profile, nil
	}

	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperrors.ErrProfileNotFound {
		return nil, err
	}

	profile = entities.NewTrainerProfile(trainer.Id, trainer.FirstName, trainer.LastName)
	if createErr := s.profileRepo.Create(ctx, profile); createErr != nil {
		s.logger.ErrorContext(ctx, "Failed to auto-create trainer profile",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(createErr))
		return nil, createErr
	}
	return profile, nil
}

func (s *AdminTrainerService) UpdateAccountInternalTrainerAccess(ctx context.Context, cmd commands.UpdateAccountInternalTrainerAccessCommand) error {
	s.logger.InfoContext(ctx, "Admin updating internal trainer access",
		zap.String("account_id", cmd.AccountID.String()),
		zap.String("account_email", cmd.AccountEmail),
		zap.Bool("can_view_internal_trainers", cmd.CanViewInternalTrainers),
		zap.String("admin_email", cmd.AdminEmail))

	var (
		account *entities.Account
		err     error
	)
	if cmd.AccountID != uuid.Nil {
		account, err = s.accountRepo.GetAccountById(ctx, cmd.AccountID)
	} else {
		account, err = s.accountRepo.GetAccountByEmail(ctx, cmd.AccountEmail)
	}
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "account_not_found")
	}

	prev := account.CanViewInternalTrainers
	account.SetCanViewInternalTrainers(cmd.CanViewInternalTrainers)

	if prev != cmd.CanViewInternalTrainers {
		if trainerRepo, ok := s.trainerRepo.(internalTrainerTouchRepository); ok {
			if err := trainerRepo.TouchInternalTrainersUpdatedAt(ctx, time.Now().UTC()); err != nil {
				return err
			}
		}
	}

	if err := s.accountRepo.Update(ctx, account); err != nil {
		return err
	}
	setInternalTrainerAccessOverride(account.Id, cmd.CanViewInternalTrainers)

	metadata := fmt.Sprintf(`{"old":%v,"new":%v}`, prev, cmd.CanViewInternalTrainers)
	action := entities.NewAdminAction(
		cmd.AdminEmail,
		"update_internal_trainer_access",
		account.Id,
		"account",
		metadata,
	)

	if err := s.adminActionRepo.Create(ctx, action); err != nil {
		s.logger.ErrorContext(ctx, "Failed to log admin action",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
	}

	if s.notificationSvc != nil {
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{account.Id}, SyncTrainers)
	}

	return nil
}

func (s *AdminTrainerService) GetStats(ctx context.Context) (dtos.AdminStatsDto, error) {
	var (
		totalTrainers            int64
		freeAccessCount          int64
		newThisMonth             int64
		subStats                 repositories.SubscriptionStats
		pendingVerificationCount int64
		verifiedThisMonthCount   int64
		failedDeletionsCount     int64
		partialDeletionsCount    int64
		staleInProgressCount     int64
	)

	now := time.Now().UTC()
	firstOfMonth := now.Truncate(24*time.Hour).AddDate(0, 0, -now.Day()+1)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var err error
		totalTrainers, err = s.trainerRepo.CountTotal(gctx)
		return err
	})
	g.Go(func() error {
		var err error
		freeAccessCount, err = s.accountRepo.CountTrainersWithFreeAccess(gctx)
		return err
	})
	g.Go(func() error {
		var err error
		newThisMonth, err = s.trainerRepo.CountCreatedSince(gctx, firstOfMonth)
		return err
	})
	g.Go(func() error {
		var err error
		subStats, err = s.subscriptionRepo.GetSubscriptionStats(gctx)
		return err
	})
	g.Go(func() error {
		var err error
		pendingVerificationCount, err = s.accountRepo.CountTrainersPendingVerification(gctx)
		return err
	})
	g.Go(func() error {
		var err error
		verifiedThisMonthCount, err = s.accountRepo.CountTrainersVerifiedSince(gctx, firstOfMonth)
		return err
	})
	g.Go(func() error {
		var err error
		failedDeletionsCount, err = s.deletionRepo.CountByStatus(gctx, entities.DeletionStatusFailed)
		return err
	})
	g.Go(func() error {
		var err error
		partialDeletionsCount, err = s.deletionRepo.CountByStatus(gctx, entities.DeletionStatusPartial)
		return err
	})
	g.Go(func() error {
		var err error
		staleInProgressCount, err = s.deletionRepo.CountStaleInProgress(gctx, entities.DeletionStaleThreshold)
		return err
	})

	if err := g.Wait(); err != nil {
		s.logger.ErrorContext(ctx, "Failed to collect admin stats", zap.Error(err))
		return dtos.AdminStatsDto{}, err
	}

	return dtos.AdminStatsDto{
		TotalTrainers:            totalTrainers,
		FreeAccessCount:          freeAccessCount,
		ActiveSubscriptionsCount: subStats.ActiveCount,
		TrialingCount:            subStats.TrialingCount,
		ProPlanCount:             subStats.ProCount,
		ExpiringSoonCount:        subStats.ExpiringSoonCount,
		NewTrainersThisMonth:     newThisMonth,
		PendingVerificationCount: pendingVerificationCount,
		VerifiedThisMonthCount:   verifiedThisMonthCount,
		FailedDeletionsCount:     failedDeletionsCount,
		PartialDeletionsCount:    partialDeletionsCount,
		StaleInProgressDeletions: staleInProgressCount,
	}, nil
}

func (s *AdminTrainerService) GetActionsPaginated(ctx context.Context, page, pageSize int) (dtos.PaginatedResponse[dtos.AdminActionDto], error) {
	actions, total, err := s.adminActionRepo.GetPaginated(ctx, page, pageSize)
	if err != nil {
		return dtos.PaginatedResponse[dtos.AdminActionDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToAdminActionDTOs(actions), page, pageSize, total), nil
}
