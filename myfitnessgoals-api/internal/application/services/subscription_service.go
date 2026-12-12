package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type SubscriptionService struct {
	currentUser      interfaces.CurrentUserService
	subGateway       gateway.SubscriptionGateway
	custGateway      gateway.CustomerGateway
	webhookGateway   gateway.WebhookGateway
	subscriptionRepo repositories.SubscriptionRepository
	contractRepo     repositories.TrainingContractRepository
	paymentRepo      repositories.PaymentRepository
	webhookEventRepo repositories.WebhookEventRepository
	referralRepo     repositories.ReferralRepository
	accounts         repositories.AccountRepository
	dCache           cache.Client
	notif            interfaces.NotificationService
	logger           logging.UnifiedLogger
}

func NewSubscriptionService(
	currentUser interfaces.CurrentUserService,
	subGateway gateway.SubscriptionGateway,
	custGateway gateway.CustomerGateway,
	webhookGateway gateway.WebhookGateway,
	subscriptionRepo repositories.SubscriptionRepository,
	contractRepo repositories.TrainingContractRepository,
	paymentRepo repositories.PaymentRepository,
	webhookEventRepo repositories.WebhookEventRepository,
	referralRepo repositories.ReferralRepository,
	accounts repositories.AccountRepository,
	dCache cache.Client,
	notif interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.SubscriptionService {
	return &SubscriptionService{
		currentUser:      currentUser,
		subGateway:       subGateway,
		custGateway:      custGateway,
		webhookGateway:   webhookGateway,
		subscriptionRepo: subscriptionRepo,
		contractRepo:     contractRepo,
		paymentRepo:      paymentRepo,
		webhookEventRepo: webhookEventRepo,
		referralRepo:     referralRepo,
		accounts:         accounts,
		dCache:           dCache,
		notif:            notif,
		logger:           logger,
	}
}

func (s *SubscriptionService) GetPlans(ctx context.Context) (any, error) {
	me, err := s.currentUser.Get(ctx)
	if err != nil {
		return nil, err
	}
	if me.Type != entities.TrainerAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "web_only_for_trainers")
	}

	plans, err := s.subGateway.ListPlans(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to list plans", zap.Error(err))
		return nil, err
	}

	// Prepend the Free plan (not a Stripe product) and sort by ClientLimit
	// ascending so the response is always Free → Starter → Pro → Business → Elite.
	// Stripe ListPlans order is not guaranteed; the mobile renders the array
	// verbatim, so deterministic order is a contract.
	freePlan := gateway.PlanModel{
		Name:        "free",
		Amount:      0,
		Currency:    "eur",
		Interval:    "month",
		ClientLimit: valueobjects.MaxClients("free"),
	}
	allPlans := append([]gateway.PlanModel{freePlan}, plans...)
	sort.SliceStable(allPlans, func(i, j int) bool {
		return allPlans[i].ClientLimit < allPlans[j].ClientLimit
	})

	return dtos.ToPlanDTOs(allPlans), nil
}

func (s *SubscriptionService) GetPlanForTrainer(ctx context.Context, trainerID uuid.UUID) (string, error) {
	sub, err := s.subscriptionRepo.GetLatestActiveByUserID(ctx, trainerID)
	if err != nil {
		return "", err
	}
	if sub != nil && sub.IsActive() {
		return sub.Plan, nil
	}
	if s.referralRepo != nil {
		referral, err := s.referralRepo.GetActiveTrialByTrainerID(ctx, trainerID, time.Now().UTC())
		if err != nil {
			return "", err
		}
		if referral != nil {
			return "pro", nil
		}
	}
	return "free", nil
}

func (s *SubscriptionService) GetTrainerClientLimit(ctx context.Context) (*dtos.TrainerClientLimitDTO, error) {
	me, err := s.currentUser.Get(ctx)
	if err != nil {
		return nil, err
	}

	if me.Type != entities.TrainerAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "web_only_for_trainers")
	}

	plan, err := s.GetPlanForTrainer(ctx, me.Id)
	if err != nil {
		return nil, err
	}

	activeCount, err := s.contractRepo.CountActiveByTrainerID(ctx, me.Id)
	if err != nil {
		return nil, err
	}

	// Trainers with admin-granted free access bypass plan limits entirely
	// (mirrors TrainingContractService.enforceTrainerClientLimit). Surface
	// this to the mobile client via has_free_access + the -1 sentinel so the
	// UI never renders an upgrade prompt for them.
	maxAllowed := valueobjects.MaxClients(plan)
	if me.HasFreeAccess {
		maxAllowed = -1
	}

	return &dtos.TrainerClientLimitDTO{
		Plan:               plan,
		CurrentClientCount: activeCount,
		MaxAllowed:         maxAllowed,
		HasFreeAccess:      me.HasFreeAccess,
	}, nil
}

// GetSubscriptionStatus returns a snapshot the mobile client uses to decide
// whether to render the regular dashboard or route to the paywall. It is safe
// to call without an active subscription (and the route bypasses
// RequireSubscription so an expired trainer can still reach it).
func (s *SubscriptionService) GetSubscriptionStatus(ctx context.Context) (*dtos.SubscriptionStatusDTO, error) {
	me, err := s.currentUser.Get(ctx)
	if err != nil {
		return nil, err
	}

	if me.Type != entities.TrainerAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "web_only_for_trainers")
	}

	now := time.Now().UTC()

	var (
		referral *entities.TrainerReferral
		sub      *entities.Subscription
	)

	if s.referralRepo != nil {
		referral, err = s.referralRepo.GetActiveTrialByTrainerID(ctx, me.Id, now)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to load referral trial for status",
				zap.String("trainer_id", me.Id.String()), zap.Error(err))
			return nil, err
		}
	}

	if s.subscriptionRepo != nil {
		sub, err = s.subscriptionRepo.GetLatestActiveByUserID(ctx, me.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to load subscription for status",
				zap.String("trainer_id", me.Id.String()), zap.Error(err))
			return nil, err
		}
	}

	activeCount, err := s.contractRepo.CountActiveByTrainerID(ctx, me.Id)
	if err != nil {
		return nil, err
	}

	dto := &dtos.SubscriptionStatusDTO{
		Plan:               "free",
		SubscriptionStatus: "none",
		HasFreeAccess:      me.HasFreeAccess,
		CurrentClientCount: activeCount,
	}

	switch {
	case me.HasFreeAccess:
		dto.Plan = "pro"
		dto.SubscriptionStatus = "active"
		dto.IsActive = true
	case sub != nil:
		dto.Plan = sub.Plan
		dto.SubscriptionStatus = string(sub.Status)
		dto.IsActive = true
		dto.CurrentPeriodEnd = sub.CurrentPeriodEnd
	case referral != nil:
		dto.Plan = "pro"
		dto.SubscriptionStatus = "trialing"
		dto.IsActive = true
		dto.IsTrial = true
		trialEnds := referral.TrialEndsAt
		dto.TrialEndsAt = &trialEnds
	default:
		// Free is a first-class active state: trainers without a paid sub,
		// trial, or admin-granted free access get the Free tier with full
		// app access up to the 3-client cap. The mobile renders the paywall
		// off IsActive=false, so this must report true.
		dto.Plan = "free"
		dto.SubscriptionStatus = "free"
		dto.IsActive = true
	}

	dto.MaxAllowedClients = valueobjects.MaxClients(dto.Plan)
	// RequiresUpgrade is an advisory signal for grandfathered trainers whose
	// historical client count exceeds the plan they are now on (e.g. former
	// paid trainer who downgraded to Free with >3 active contracts). It is
	// NOT a gate: existing contracts remain accessible; only NEW accepts are
	// blocked by enforceTrainerClientLimit at contract acceptance.
	//
	// HasFreeAccess (admin-granted) trainers bypass all caps the same way
	// GetTrainerClientLimit does -- they must never see the upgrade hint
	// even if their active-contract count exceeds the nominal Pro cap.
	if me.HasFreeAccess {
		dto.RequiresUpgrade = false
	} else {
		dto.RequiresUpgrade = activeCount > dto.MaxAllowedClients
	}

	return dto, nil
}

func (s *SubscriptionService) Create(ctx context.Context, cmd *commands.CreateSubscriptionCommand) (*string, error) {
	s.logger.InfoContext(ctx, "Creating subscription session",
		zap.String("plan", cmd.Plan))

	me, err := s.currentUser.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user for subscription", err)
		return nil, err
	}

	acc, err := s.accounts.GetAccountById(ctx, me.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get account for subscription",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return nil, err
	}

	if err = acc.CanSubscribe(); err != nil {
		s.logger.WarnContext(ctx, "Account cannot subscribe",
			zap.String("user_id", me.Id.String()),
			zap.String("account_id", acc.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	// Check if user already has an active subscription with the same plan
	// Edge cases handled:
	// - CancelAtPeriodEnd: allow resubscription (user is "coming back")
	// - Past due/incomplete: allow resubscription (fresh payment attempt)
	// - Trialing: treated as active (blocks duplicate, allows upgrade)
	existingSub, err := s.subscriptionRepo.GetLatestActiveByUserID(ctx, me.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check existing subscription",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return nil, err
	}
	if existingSub != nil &&
		existingSub.Plan == cmd.Plan &&
		existingSub.IsActive() &&
		!existingSub.CancelAtPeriodEnd {
		s.logger.WarnContext(ctx, "User already has active subscription with same plan",
			zap.String("user_id", me.Id.String()),
			zap.String("plan", cmd.Plan),
			zap.String("existing_subscription_id", existingSub.StripeSubscriptionID))
		return nil, apperrors.NewConflictError(
			apperrors.ErrSubscriptionPlanAlreadyActive,
			"subscription_plan_already_active",
		)
	}

	trainer, err := s.currentUser.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer for subscription", err,
			zap.String("user_id", me.Id.String()))
		return nil, err
	}

	if err := s.ensureStripeCustomer(ctx, acc, trainer); err != nil {
		s.logger.ErrorContext(ctx, "Failed to ensure Stripe customer",
			zap.String("user_id", me.Id.String()),
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	checkoutURL, err := s.createCheckoutSession(ctx, *acc.StripeCustomerId, me.Id, cmd.Plan)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create subscription session",
			zap.String("stripe_customer_id", *acc.StripeCustomerId),
			zap.String("plan", cmd.Plan),
			zap.Error(err))
		return nil, err
	}

	s.logger.InfoContext(ctx, "Subscription session created successfully",
		zap.String("user_id", me.Id.String()),
		zap.String("plan", cmd.Plan),
		zap.String("stripe_customer_id", *acc.StripeCustomerId),
		zap.String("checkout_url", checkoutURL))

	return &checkoutURL, nil
}

func (s *SubscriptionService) createCheckoutSession(ctx context.Context, customerID string, userID uuid.UUID, plan string) (string, error) {
	if s.referralRepo == nil || plan != "pro" {
		return s.subGateway.CreateCheckoutSession(ctx, customerID, userID.String(), plan)
	}

	referral, err := s.referralRepo.GetActiveTrialByTrainerID(ctx, userID, time.Now().UTC())
	if err != nil {
		return "", err
	}
	if referral == nil {
		return s.subGateway.CreateCheckoutSession(ctx, customerID, userID.String(), plan)
	}

	trialDays := remainingTrialDays(referral.TrialEndsAt, time.Now().UTC())
	if trialDays <= 0 {
		return s.subGateway.CreateCheckoutSession(ctx, customerID, userID.String(), plan)
	}

	return s.subGateway.CreateTrialCheckoutSession(ctx, customerID, userID.String(), plan, trialDays)
}

func remainingTrialDays(trialEndsAt, now time.Time) int64 {
	remaining := trialEndsAt.Sub(now)
	if remaining <= 0 {
		return 0
	}

	days := int64(remaining / (24 * time.Hour))
	if remaining%(24*time.Hour) != 0 {
		days++
	}
	if days > 30 {
		return 30
	}
	return days
}

func (s *SubscriptionService) ensureStripeCustomer(ctx context.Context, acc *entities.Account, trainer *entities.Trainer) error {
	return s.accounts.Transaction(ctx, func(txCtx context.Context, txRepo repositories.AccountRepository) error {
		lockedAcc, err := txRepo.GetAccountForUpdate(txCtx, acc.Id)
		if err != nil {
			return err
		}

		if lockedAcc.StripeCustomerId != nil && *lockedAcc.StripeCustomerId != "" {
			acc.StripeCustomerId = lockedAcc.StripeCustomerId
			return nil
		}

		customerID, err := s.custGateway.Create(txCtx,
			string(lockedAcc.Email),
			trainer.GetFullName(),
			trainer.Id.String(),
			lockedAcc.Country,
		)
		if err != nil {
			return err
		}

		lockedAcc.StripeCustomerId = &customerID
		if err := txRepo.Update(txCtx, lockedAcc); err != nil {
			return err
		}

		acc.StripeCustomerId = lockedAcc.StripeCustomerId
		return nil
	})
}

func (s *SubscriptionService) ProcessWebhook(ctx context.Context, payload []byte, signature string) error {
	s.logger.InfoContext(ctx, "Processing webhook",
		zap.Int("payload_size", len(payload)))

	// Process the webhook event (single signature verification)
	result, err := s.webhookGateway.ProcessEvent(ctx, payload, signature)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to process webhook event", zap.Error(err))
		return err
	}

	// Atomically claim the event for processing (race-condition safe idempotency)
	webhookEvent := entities.NewWebhookEvent(result.EventID, result.EventType)
	if err := s.webhookEventRepo.TryClaim(ctx, webhookEvent); err != nil {
		if errors.Is(err, repositories.ErrEventAlreadyProcessed) {
			s.logger.InfoContext(ctx, "Webhook event already processed, skipping",
				zap.String("event_id", result.EventID),
				zap.String("event_type", result.EventType))
			return nil
		}
		s.logger.ErrorContext(ctx, "Failed to claim webhook event",
			zap.String("event_id", result.EventID),
			zap.Error(err))
		return err
	}

	// Process subscription if present
	if result.Subscription != nil {
		if err := s.persistSubscription(ctx, result.Subscription); err != nil {
			s.logger.ErrorContext(ctx, "Failed to persist subscription",
				zap.String("subscription_id", result.Subscription.StripeSubscriptionID),
				zap.String("user_id", result.Subscription.UserID.String()),
				zap.Error(err))
			return err
		}

		s.invalidateSubscriptionCache(ctx, result.Subscription.UserID)
		s.updateReferralFromSubscription(ctx, result.Subscription)

		// Send push notification based on subscription status
		s.notifySubscriptionChange(ctx, result.Subscription)

		s.logger.InfoContext(ctx, "Subscription processed",
			zap.String("user_id", result.Subscription.UserID.String()),
			zap.String("subscription_id", result.Subscription.StripeSubscriptionID),
			zap.String("status", string(result.Subscription.Status)),
			zap.String("plan", result.Subscription.Plan))
	}

	// Process payment if present
	if result.Payment != nil {
		if err := s.persistPayment(ctx, result.Payment); err != nil {
			s.logger.ErrorContext(ctx, "Failed to persist payment",
				zap.String("stripe_payment_id", result.Payment.StripePaymentID),
				zap.Error(err))
			return err
		}

		// Send push notification based on payment status
		s.notifyPaymentChange(ctx, result.Payment)

		s.logger.InfoContext(ctx, "Payment processed",
			zap.String("user_id", result.Payment.UserID.String()),
			zap.String("stripe_payment_id", result.Payment.StripePaymentID),
			zap.String("status", string(result.Payment.Status)))
	}

	s.logger.InfoContext(ctx, "Webhook processed successfully",
		zap.String("event_id", result.EventID),
		zap.String("event_type", result.EventType))

	return nil
}

func (s *SubscriptionService) invalidateSubscriptionCache(ctx context.Context, userID uuid.UUID) {
	s.InvalidateSubscriptionCache(ctx, userID)
}

func (s *SubscriptionService) persistSubscription(ctx context.Context, sub *entities.Subscription) error {
	return s.subscriptionRepo.Upsert(ctx, sub)
}

func (s *SubscriptionService) persistPayment(ctx context.Context, payment *entities.Payment) error {
	return s.paymentRepo.Upsert(ctx, payment)
}

func (s *SubscriptionService) CheckIsSubscriptionActive(ctx context.Context) (bool, error) {
	me, err := s.currentUser.Get(ctx)
	if err != nil {
		return false, err
	}

	// Clients always have free access
	if me.Type == entities.ClientAccount || me.HasFreeAccess {
		return true, nil
	}

	if s.accounts != nil {
		account, err := s.accounts.GetAccountById(ctx, me.Id)
		if err != nil {
			return false, err
		}
		if account.HasFreeAccess {
			return true, nil
		}
	}

	if active, ok := getCachedTrainerSubscriptionAccess(ctx, s.dCache, s.logger, me.Id); ok {
		return active, nil
	}

	active, ttl, err := calculateTrainerSubscriptionAccess(ctx, s.subscriptionRepo, s.referralRepo, s.contractRepo, me.Id)
	if err != nil {
		return false, err
	}

	cacheTrainerSubscriptionAccess(ctx, s.dCache, s.logger, me.Id, active, ttl)
	return active, nil
}

func ComposeSubActivityCacheKey(userId string) string {
	return fmt.Sprintf("subscription-status-%s", userId)
}

func (s *SubscriptionService) InvalidateSubscriptionCache(ctx context.Context, trainerID uuid.UUID) {
	invalidateTrainerSubscriptionAccessCache(ctx, s.dCache, s.logger, trainerID)
}

func (s *SubscriptionService) updateReferralFromSubscription(ctx context.Context, sub *entities.Subscription) {
	if s.referralRepo == nil || sub == nil || sub.StripeSubscriptionID == "" {
		return
	}

	referral, err := s.referralRepo.GetLatestUnconvertedByReferredTrainerID(ctx, sub.UserID)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to resolve referral conversion",
			zap.String("trainer_id", sub.UserID.String()),
			zap.Error(err))
		return
	}
	if referral == nil {
		return
	}

	now := time.Now().UTC()
	if sub.Status == entities.SubscriptionStatusActive {
		s.markReferralConverted(ctx, referral, sub.StripeSubscriptionID, now)
		return
	}

	if isReferralExpiryStatus(sub.Status) || !referral.TrialEndsAt.After(now) {
		s.markReferralExpired(ctx, referral, now)
	}
}

func (s *SubscriptionService) maybeConvertReferral(ctx context.Context, sub *entities.Subscription) {
	s.updateReferralFromSubscription(ctx, sub)
}

func (s *SubscriptionService) markReferralConverted(ctx context.Context, referral *entities.TrainerReferral, stripeSubscriptionID string, now time.Time) {
	if err := s.referralRepo.MarkConverted(ctx, referral.ID, stripeSubscriptionID, now); err != nil {
		s.logger.WarnContext(ctx, "Failed to mark referral converted",
			zap.String("referral_id", referral.ID.String()),
			zap.Error(err))
		return
	}

	if s.notif != nil {
		_ = s.notif.SilentSync(ctx, uuid.UUIDs{referral.AffiliateTrainerID, referral.ReferredTrainerID}, SyncTrainers)
	}
}

func (s *SubscriptionService) markReferralExpired(ctx context.Context, referral *entities.TrainerReferral, now time.Time) {
	if err := s.referralRepo.MarkExpired(ctx, referral.ID, now); err != nil {
		s.logger.WarnContext(ctx, "Failed to mark referral expired",
			zap.String("referral_id", referral.ID.String()),
			zap.Error(err))
		return
	}

	if s.notif != nil {
		_ = s.notif.SilentSync(ctx, uuid.UUIDs{referral.AffiliateTrainerID, referral.ReferredTrainerID}, SyncTrainers)
	}
}

func isReferralExpiryStatus(status entities.SubscriptionStatus) bool {
	switch status {
	case entities.SubscriptionStatusCanceled,
		entities.SubscriptionStatusIncompleteExpired,
		entities.SubscriptionStatusPastDue,
		entities.SubscriptionStatusUnpaid:
		return true
	default:
		return false
	}
}

// notifySubscriptionChange sends push notification based on subscription status change
func (s *SubscriptionService) notifySubscriptionChange(ctx context.Context, sub *entities.Subscription) {
	var titleKey, bodyKey string

	switch sub.Status {
	case entities.SubscriptionStatusActive:
		titleKey = localization.KeySubscriptionConfirmedTitle
		bodyKey = localization.KeySubscriptionConfirmedBody
	case entities.SubscriptionStatusCanceled:
		titleKey = localization.KeySubscriptionCancelledTitle
		bodyKey = localization.KeySubscriptionCancelledBody
	default:
		// No notification for other statuses (incomplete, past_due, etc.)
		return
	}

	if err := s.notif.PushSync(ctx, uuid.UUIDs{sub.UserID}, titleKey, bodyKey); err != nil {
		s.logger.WarnContext(ctx, "Failed to send subscription notification",
			zap.String("user_id", sub.UserID.String()),
			zap.String("status", string(sub.Status)),
			zap.Error(err))
	}
}

// notifyPaymentChange sends push notification based on payment status change
func (s *SubscriptionService) notifyPaymentChange(ctx context.Context, payment *entities.Payment) {
	var titleKey, bodyKey string

	switch payment.Status {
	case entities.PaymentStatusSucceeded:
		titleKey = localization.KeyPaymentSuccessfulTitle
		bodyKey = localization.KeyPaymentSuccessfulBody
	case entities.PaymentStatusFailed:
		titleKey = localization.KeyPaymentFailedTitle
		bodyKey = localization.KeyPaymentFailedBody
	default:
		// No notification for pending, canceled, refunded
		return
	}

	if err := s.notif.PushSync(ctx, uuid.UUIDs{payment.UserID}, titleKey, bodyKey); err != nil {
		s.logger.WarnContext(ctx, "Failed to send payment notification",
			zap.String("user_id", payment.UserID.String()),
			zap.String("status", string(payment.Status)),
			zap.Error(err))
	}
}
