package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"
)

type accountCleanupService struct {
	cleanupRepo  repositories.CleanupRepository
	subRepo      repositories.SubscriptionRepository
	deletionRepo repositories.AccountDeletionRepository
	subGateway   gateway.SubscriptionGateway
	uploadSvc    objectstorage.UploadService
	notifSvc     interfaces.NotificationService
	logger       logging.UnifiedLogger
}

func NewAccountCleanupService(
	cleanupRepo repositories.CleanupRepository,
	subRepo repositories.SubscriptionRepository,
	deletionRepo repositories.AccountDeletionRepository,
	subGateway gateway.SubscriptionGateway,
	uploadSvc objectstorage.UploadService,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.AccountCleanupService {
	return &accountCleanupService{
		cleanupRepo:  cleanupRepo,
		subRepo:      subRepo,
		deletionRepo: deletionRepo,
		subGateway:   subGateway,
		uploadSvc:    uploadSvc,
		notifSvc:     notifSvc,
		logger:       logger,
	}
}

func (s *accountCleanupService) CleanupAccount(ctx context.Context, accountID uuid.UUID, accountType, email string) error {
	s.logger.InfoContext(ctx, "Starting account cleanup",
		zap.String("account_id", accountID.String()),
		zap.String("account_type", accountType))

	record := entities.NewAccountDeletionRecord(accountID, accountType, email)
	recordSaved := true
	if err := s.deletionRepo.Create(ctx, record); err != nil {
		recordSaved = false
		s.logger.WarnContext(ctx, "Failed to create deletion record — continuing cleanup",
			zap.String("account_id", accountID.String()),
			zap.Error(err))
	}

	finalizeRecord := func(status, failedStep, errMsg string) {
		if !recordSaved {
			return
		}
		now := time.Now().UTC()
		var completedAt *time.Time
		if status != entities.DeletionStatusFailed {
			completedAt = &now
		}
		// Use a detached context so a cancelled parent (e.g. request timeout) does
		// not prevent the audit record from being updated.
		finalCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if updateErr := s.deletionRepo.UpdateStatus(finalCtx, record.ID, status, failedStep, entities.SanitizeErrorMessage(errMsg), completedAt); updateErr != nil {
			s.logger.WarnContext(ctx, "Failed to update deletion record status",
				zap.String("account_id", accountID.String()),
				zap.String("status", status),
				zap.Error(updateErr))
		}
	}

	// Step 1: Cancel active Stripe subscription (abort if Stripe API fails)
	activeSub, err := s.subRepo.GetLatestActiveByUserID(ctx, accountID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to lookup active subscription",
			zap.String("account_id", accountID.String()),
			zap.Error(err))
		finalizeRecord(entities.DeletionStatusFailed, entities.DeletionStepStripeCancel, err.Error())
		return fmt.Errorf("failed to lookup subscription: %w", err)
	}

	if activeSub != nil {
		s.logger.InfoContext(ctx, "Canceling active Stripe subscription",
			zap.String("account_id", accountID.String()),
			zap.String("stripe_subscription_id", activeSub.StripeSubscriptionID))

		if err := s.subGateway.CancelSubscription(ctx, activeSub.StripeSubscriptionID); err != nil {
			s.logger.ErrorContext(ctx, "Failed to cancel Stripe subscription — aborting cleanup",
				zap.String("account_id", accountID.String()),
				zap.String("stripe_subscription_id", activeSub.StripeSubscriptionID),
				zap.Error(err))
			finalizeRecord(entities.DeletionStatusFailed, entities.DeletionStepStripeCancel, err.Error())
			return fmt.Errorf("failed to cancel Stripe subscription: %w", err)
		}
	}

	// Step 2: Send logout to all devices (before DB transaction clears FCM tokens)
	_ = s.notifSvc.LogoutSync(ctx, uuid.UUIDs{accountID})

	// Step 3: DB transaction — collect partner IDs and S3 URLs, hard-delete data, anonymize
	var s3URLs []string
	var affectedPartnerIDs uuid.UUIDs

	txErr := s.cleanupRepo.RunInTransaction(ctx, func(ctx context.Context, txRepo repositories.CleanupRepository) error {
		// Collect chat partner IDs before deletion (for sync notification)
		partnerIDs, err := txRepo.GetChatPartnerIDs(ctx, accountID, accountType)
		if err != nil {
			return err
		}
		affectedPartnerIDs = partnerIDs

		// Collect all S3 URLs before deletion
		messageAssetURLs, err := txRepo.GetMessageAssetURLsByAccountChats(ctx, accountID, accountType)
		if err != nil {
			return err
		}

		accountAssetURLs, err := txRepo.GetAccountAssetURLs(ctx, accountID)
		if err != nil {
			return err
		}

		s3URLs = make([]string, 0, len(messageAssetURLs)+len(accountAssetURLs))
		s3URLs = append(s3URLs, messageAssetURLs...)
		s3URLs = append(s3URLs, accountAssetURLs...)

		// Hard-delete messages (FK cascade handles message_assets)
		msgCount, err := txRepo.HardDeleteMessagesByAccountChats(ctx, accountID, accountType)
		if err != nil {
			return err
		}

		// Hard-delete chats
		chatCount, err := txRepo.HardDeleteChatsByAccount(ctx, accountID, accountType)
		if err != nil {
			return err
		}

		// Hard-delete account assets
		assetCount, err := txRepo.HardDeleteAccountAssets(ctx, accountID)
		if err != nil {
			return err
		}

		// Hard-delete activity log entries (subject and actor) — append-only audit
		// data is erased rather than left de-identified.
		activityCount, err := txRepo.HardDeleteActivityByAccount(ctx, accountID)
		if err != nil {
			return err
		}

		// Cancel subscription records in DB
		if err := txRepo.CancelSubscriptionRecords(ctx, accountID); err != nil {
			return err
		}

		// Anonymize account + profile
		if err := txRepo.AnonymizeAccount(ctx, accountID, accountType); err != nil {
			return err
		}

		s.logger.InfoContext(ctx, "Account cleanup DB transaction completed",
			zap.String("account_id", accountID.String()),
			zap.Int64("messages_deleted", msgCount),
			zap.Int64("chats_deleted", chatCount),
			zap.Int64("account_assets_deleted", assetCount),
			zap.Int64("activity_logs_deleted", activityCount),
			zap.Int("s3_urls_collected", len(s3URLs)))

		return nil
	})

	if txErr != nil {
		s.logger.ErrorContext(ctx, "Account cleanup DB transaction failed",
			zap.String("account_id", accountID.String()),
			zap.Error(txErr))
		finalizeRecord(entities.DeletionStatusFailed, entities.DeletionStepDBTransaction, txErr.Error())
		return fmt.Errorf("account cleanup transaction failed: %w", txErr)
	}

	// Step 4: Notify affected chat partners to sync (best-effort)
	if len(affectedPartnerIDs) > 0 {
		s.logger.InfoContext(ctx, "Sending sync to affected chat partners",
			zap.Int("partner_count", len(affectedPartnerIDs)))
		_ = s.notifSvc.SilentSync(ctx, affectedPartnerIDs, SyncMessages, SyncClients, SyncTrainers, SyncTrainingContracts)
	}

	// Step 5: Delete S3 files (best-effort — log failures, don't fail request)
	s3Failed := false
	for _, url := range s3URLs {
		if err := s.uploadSvc.DeleteFileByURL(ctx, url); err != nil {
			s3Failed = true
			s.logger.WarnContext(ctx, "Failed to delete S3 file during account cleanup",
				zap.String("account_id", accountID.String()),
				zap.String("url", url),
				zap.Error(err))
		}
	}

	if s3Failed {
		finalizeRecord(entities.DeletionStatusPartial, "", "one or more S3 files could not be deleted")
	} else {
		finalizeRecord(entities.DeletionStatusCompleted, "", "")
	}

	s.logger.InfoContext(ctx, "Account cleanup completed successfully",
		zap.String("account_id", accountID.String()),
		zap.Int("s3_files_processed", len(s3URLs)))

	return nil
}
