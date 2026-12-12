package services

import (
	"context"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/email"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TrainerService struct {
	trainerRepo        repositories.TrainerRepository
	accountRepo        repositories.AccountRepository
	affiliateRepo      repositories.AffiliateRepository
	referralRepo       repositories.ReferralRepository
	profileRepo        repositories.TrainerProfileRepository
	tagAssignRepo      repositories.TrainerTagAssignmentRepository
	currentUserService interfaces.CurrentUserService
	notificationSvc    interfaces.NotificationService
	emailSender        email.Sender
	logger             logging.UnifiedLogger
}

func NewTrainer(
	trainerRepo repositories.TrainerRepository,
	accountRepo repositories.AccountRepository,
	currentUserService interfaces.CurrentUserService,
	emailSender email.Sender,
	logger logging.UnifiedLogger,
) interfaces.TrainerService {
	return NewTrainerWithReferrals(
		trainerRepo,
		accountRepo,
		nil,
		nil,
		nil,
		nil,
		currentUserService,
		nil,
		emailSender,
		logger,
	)
}

func NewTrainerWithReferrals(
	trainerRepo repositories.TrainerRepository,
	accountRepo repositories.AccountRepository,
	affiliateRepo repositories.AffiliateRepository,
	referralRepo repositories.ReferralRepository,
	profileRepo repositories.TrainerProfileRepository,
	tagAssignRepo repositories.TrainerTagAssignmentRepository,
	currentUserService interfaces.CurrentUserService,
	notificationSvc interfaces.NotificationService,
	emailSender email.Sender,
	logger logging.UnifiedLogger,
) interfaces.TrainerService {
	return &TrainerService{
		trainerRepo:        trainerRepo,
		accountRepo:        accountRepo,
		affiliateRepo:      affiliateRepo,
		referralRepo:       referralRepo,
		profileRepo:        profileRepo,
		tagAssignRepo:      tagAssignRepo,
		currentUserService: currentUserService,
		notificationSvc:    notificationSvc,
		emailSender:        emailSender,
		logger:             logger,
	}
}

// isUniqueViolation checks if the error is a database unique constraint violation
func isTrainerUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	errMsg := strings.ToLower(err.Error())
	// PostgreSQL unique violation error codes and messages
	return strings.Contains(errMsg, "unique constraint") ||
		strings.Contains(errMsg, "duplicate key") ||
		strings.Contains(errMsg, "23505") // PostgreSQL unique violation error code
}

func (s *TrainerService) RegisterTrainer(ctx context.Context, command *commands.RegisterTrainerCommand) (*commands.LoginResult, error) {
	command.Email = valueobjects.NormalizeEmail(command.Email)

	s.logger.InfoContext(ctx, "Registering trainer",
		zap.String("email", command.Email),
		zap.String("first_name", command.FirstName))

	country := strings.TrimSpace(strings.ToUpper(command.Country))
	if country == "" {
		s.logger.WarnContext(ctx, "Registration attempted without country",
			zap.String("email", command.Email))
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "country_required", nil)
	}

	if _, err := valueobjects.NewEmail(command.Email); err != nil {
		s.logger.WarnContext(ctx, "Invalid email format",
			zap.String("email", command.Email),
			zap.Error(err))
		return nil, err
	}

	trainer, err := entities.NewTrainer(
		command.FirstName,
		command.LastName,
		command.Sex,
		command.DateOfBirth,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create trainer entity", zap.Error(err))
		return nil, err
	}

	account, err := entities.NewAccount(command.Email, command.Password, entities.TrainerAccount, country, trainer.Id, command.TermsAccepted, command.PrivacyAccepted)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create account entity", zap.Error(err))
		return nil, err
	}

	if !command.HealthDataConsent {
		s.logger.WarnContext(ctx, "Trainer registration missing health data consent",
			zap.String("email", command.Email))
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "health_data_consent_required", map[string]interface{}{
			"field": "health_data_consent",
		})
	}
	account.GrantHealthDataConsent(entities.CurrentHealthDataConsentVersion)

	referralCode := strings.ToUpper(strings.TrimSpace(command.ReferralCode))
	var affiliateAccountID uuid.UUID

	// Use transaction to ensure atomic creation of both trainer and account
	// Database unique constraint on email ensures no duplicates
	err = s.accountRepo.TransactionWithTrainerAndReferral(ctx, func(txCtx context.Context, txAccountRepo repositories.AccountRepository, txTrainerRepo repositories.TrainerRepository, txAffiliateRepo repositories.AffiliateRepository, txReferralRepo repositories.ReferralRepository) error {
		if err := txTrainerRepo.Create(txCtx, trainer); err != nil {
			s.logger.ErrorContext(txCtx, "Failed to create trainer",
				zap.String("trainer_id", trainer.Id.String()),
				zap.Error(err))
			return err
		}

		if err := txAccountRepo.Create(txCtx, account); err != nil {
			// Check if error is due to duplicate email (unique constraint violation)
			if isTrainerUniqueViolation(err) {
				s.logger.WarnContext(txCtx, "Duplicate email registration attempt",
					zap.String("email", command.Email))
				return apperrors.NewConflictError(
					apperrors.ErrDuplicateEmail,
					"email_already_exists",
				)
			}
			s.logger.ErrorContext(txCtx, "Failed to create account",
				zap.String("account_id", account.Id.String()),
				zap.Error(err))
			return err
		}

		if referralCode != "" {
			txAffiliate, err := txAffiliateRepo.GetByReferralCode(txCtx, referralCode)
			if err != nil {
				s.logger.ErrorContext(txCtx, "Failed to look up referral code",
					zap.String("referral_code", referralCode),
					zap.Error(err))
				return err
			}
			if txAffiliate == nil {
				return apperrors.NewValidationError(apperrors.ErrRequiredField, "invalid_referral_code", map[string]interface{}{"field": "referral_code"})
			}
			if txAffiliate.Status != entities.TrainerAffiliateStatusActive || !txAffiliate.IsActive {
				return apperrors.NewValidationError(apperrors.ErrRequiredField, "inactive_referral_code", map[string]interface{}{"field": "referral_code"})
			}

			affiliateAccount, err := txAccountRepo.GetAccountById(txCtx, txAffiliate.AccountID)
			if err != nil {
				s.logger.ErrorContext(txCtx, "Failed to load affiliate account",
					zap.String("account_id", txAffiliate.AccountID.String()),
					zap.Error(err))
				return err
			}
			if strings.EqualFold(string(affiliateAccount.Email), command.Email) {
				return apperrors.NewValidationError(apperrors.ErrRequiredField, "self_referral_not_allowed", map[string]interface{}{"field": "referral_code"})
			}

			affiliateAccountID = txAffiliate.AccountID
			referral := entities.NewTrainerReferral(txAffiliate.TrainerID, trainer.Id, referralCode, time.Now().UTC())
			if err := txReferralRepo.Create(txCtx, referral); err != nil {
				s.logger.ErrorContext(txCtx, "Failed to create referral",
					zap.String("trainer_id", trainer.Id.String()),
					zap.String("affiliate_trainer_id", txAffiliate.TrainerID.String()),
					zap.Error(err))
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "Trainer registered successfully",
		zap.String("trainer_id", trainer.Id.String()),
		zap.String("account_id", account.Id.String()))

	// Send registration email after successful account creation
	// Email failure does not fail registration - user is already registered
	if err = sendConfirmationEmail(ctx, s.emailSender, account, trainer.FirstName, time.Now().UTC()); err != nil {
		s.logger.WarnContext(ctx, "Failed to send registration email",
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("email", command.Email),
			zap.Error(err))
	}

	if referralCode != "" {
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{affiliateAccountID, account.Id}, SyncTrainers)
	}

	// #355: the new user is logged in straight away and confirms later.
	return newLoginResult(account)
}

func (s *TrainerService) GetPaginated(ctx context.Context, page, pageSize int, search, lang string) (dtos.PaginatedResponse[dtos.TrainerDto], error) {
	s.logger.InfoContext(ctx, "Fetching paginated trainers",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.String("search", search))

	includeInternal := false
	currentUser, userErr := s.currentUserService.Get(ctx)
	if userErr == nil && currentUser != nil && currentUser.CanViewInternalTrainers {
		includeInternal = true
	}

	trainers, totalItems, err := s.trainerRepo.GetPaginated(ctx, page, pageSize, search, "verified", "", includeInternal, "featured")
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch paginated trainers", zap.Error(err))
		return dtos.PaginatedResponse[dtos.TrainerDto]{}, err
	}

	trainerDtos := dtos.ToTrainerDTOs(trainers)
	s.attachPortfolioPreviews(ctx, trainers, trainerDtos, lang)
	return dtos.NewPaginatedResponse(trainerDtos, page, pageSize, totalItems), nil
}

// attachPortfolioPreviews enriches each trainer DTO with a compact portfolio
// preview when that trainer has a published profile. Profiles and tags are
// batch-loaded (two queries total, not N+1); trainers without a published
// profile are left with a nil preview, which the DTO omits from JSON.
//
// Preview enrichment is best-effort: a repository error is logged and the list
// is returned without previews rather than failing the whole browse request.
func (s *TrainerService) attachPortfolioPreviews(ctx context.Context, trainers []entities.Trainer, trainerDtos []dtos.TrainerDto, lang string) {
	if s.profileRepo == nil || len(trainers) == 0 {
		return
	}

	trainerIds := make([]uuid.UUID, 0, len(trainers))
	for i := range trainers {
		trainerIds = append(trainerIds, trainers[i].Id)
	}

	profilesByTrainer, err := s.profileRepo.GetPublishedByTrainerIds(ctx, trainerIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to load published profiles for trainer list previews, returning list without previews",
			zap.Error(err))
		return
	}
	if len(profilesByTrainer) == 0 {
		return
	}

	tagsByTrainer := map[uuid.UUID][]entities.TrainerTag{}
	if s.tagAssignRepo != nil {
		publishedIds := make([]uuid.UUID, 0, len(profilesByTrainer))
		for id := range profilesByTrainer {
			publishedIds = append(publishedIds, id)
		}
		if loaded, tagErr := s.tagAssignRepo.GetTagsByTrainerIds(ctx, publishedIds); tagErr != nil {
			s.logger.WarnContext(ctx, "Failed to load tags for trainer list previews, previews will omit tags",
				zap.Error(tagErr))
		} else {
			tagsByTrainer = loaded
		}
	}

	for i := range trainerDtos {
		profile, ok := profilesByTrainer[trainerDtos[i].Id]
		if !ok {
			continue
		}
		trainerDtos[i].PortfolioPreview = dtos.ToPortfolioPreviewDto(profile, tagsByTrainer[trainerDtos[i].Id], lang)
		trainerDtos[i].IsVerified = profile.IsVerified
		trainerDtos[i].IsFeatured = profile.IsFeatured
	}
}

func (s *TrainerService) GetCurrentTrainer(ctx context.Context) (*dtos.TrainerDto, error) {
	s.logger.InfoContext(ctx, "Fetching current trainer")

	currentTrainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	dto := dtos.ToTrainerDto(currentTrainer)

	return dto, nil
}
