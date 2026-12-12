package services

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

const subscriptionAccessCacheTTL = time.Hour

func getCachedTrainerSubscriptionAccess(ctx context.Context, cacheClient cache.Client, logger logging.UnifiedLogger, trainerID uuid.UUID) (active, ok bool) {
	if cacheClient == nil {
		return false, false
	}

	key := ComposeSubActivityCacheKey(trainerID.String())
	cached, err := cacheClient.Get(ctx, key)
	if err != nil {
		if logger != nil {
			logger.WarnContext(ctx, "Failed to read subscription access cache",
				zap.String("trainer_id", trainerID.String()),
				zap.Error(err))
		}
		return false, false
	}
	if cached == "" {
		return false, false
	}

	active, err = strconv.ParseBool(cached)
	if err != nil {
		if logger != nil {
			logger.WarnContext(ctx, "Invalid subscription access cache value",
				zap.String("trainer_id", trainerID.String()),
				zap.String("cached_value", cached),
				zap.Error(err))
		}
		_ = cacheClient.Remove(ctx, key)
		return false, false
	}

	return active, true
}

func cacheTrainerSubscriptionAccess(ctx context.Context, cacheClient cache.Client, logger logging.UnifiedLogger, trainerID uuid.UUID, active bool, ttl time.Duration) {
	if cacheClient == nil || ttl <= 0 {
		return
	}

	key := ComposeSubActivityCacheKey(trainerID.String())
	if err := cacheClient.Set(ctx, key, strconv.FormatBool(active), ttl); err != nil && logger != nil {
		logger.WarnContext(ctx, "Failed to cache subscription access",
			zap.String("trainer_id", trainerID.String()),
			zap.Bool("is_active", active),
			zap.Error(err))
	}
}

func invalidateTrainerSubscriptionAccessCache(ctx context.Context, cacheClient cache.Client, logger logging.UnifiedLogger, trainerID uuid.UUID) {
	if cacheClient == nil {
		return
	}

	key := ComposeSubActivityCacheKey(trainerID.String())
	if err := cacheClient.Remove(ctx, key); err != nil && logger != nil {
		logger.WarnContext(ctx, "Failed to invalidate subscription access cache",
			zap.String("trainer_id", trainerID.String()),
			zap.Error(err))
	}
}

func calculateTrainerSubscriptionAccess(
	ctx context.Context,
	subscriptionRepo repositories.SubscriptionRepository,
	referralRepo repositories.ReferralRepository,
	contractRepo repositories.TrainingContractRepository,
	trainerID uuid.UUID,
) (bool, time.Duration, error) {
	now := time.Now().UTC()

	if referralRepo != nil {
		referral, err := referralRepo.GetActiveTrialByTrainerID(ctx, trainerID, now)
		if err != nil {
			return false, 0, err
		}
		if referral != nil {
			return true, subscriptionAccessTTLUntil(referral.TrialEndsAt, now), nil
		}
	}

	if subscriptionRepo != nil {
		sub, err := subscriptionRepo.GetLatestActiveByUserID(ctx, trainerID)
		if err != nil {
			return false, 0, err
		}
		if sub != nil && sub.CurrentPeriodEnd != nil && sub.CurrentPeriodEnd.After(now) {
			return true, subscriptionAccessTTLUntil(*sub.CurrentPeriodEnd, now), nil
		}
	}

	// Existing active contracts are grandfathered; plan limits are enforced only on contract acceptance.
	_ = contractRepo
	return true, subscriptionAccessCacheTTL, nil
}

func subscriptionAccessTTLUntil(deadline, now time.Time) time.Duration {
	remaining := deadline.Sub(now)
	if remaining <= 0 {
		return 0
	}
	if remaining < subscriptionAccessCacheTTL {
		return remaining
	}
	return subscriptionAccessCacheTTL
}
