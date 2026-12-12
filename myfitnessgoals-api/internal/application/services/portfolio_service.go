package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

const (
	SyncPortfolio          string = "sync_portfolio"
	portfolioStatsCacheTTL        = 15 * time.Minute
	maxTags                       = 10
	maxSocialLinks                = 6
	maxGalleryAssets              = 10
	maxTestimonials               = 5
)

// Ensure compile-time interface compliance.
var _ interfaces.PortfolioService = (*PortfolioService)(nil)

type PortfolioService struct {
	profileRepo     repositories.TrainerProfileRepository
	socialLinkRepo  repositories.TrainerSocialLinkRepository
	tagRepo         repositories.TrainerTagRepository
	tagAssignRepo   repositories.TrainerTagAssignmentRepository
	galleryRepo     repositories.TrainerGalleryAssetRepository
	testimonialRepo repositories.TrainerTestimonialRepository
	viewRepo        repositories.ProfileViewRepository
	slugHistoryRepo repositories.TrainerSlugHistoryRepository
	statsRepo       repositories.PortfolioStatsRepository
	trainerRepo     repositories.TrainerRepository
	current         interfaces.CurrentUserService
	notification    interfaces.NotificationService
	cacheClient     cache.Client
	logger          logging.UnifiedLogger
	emailGuard      confirmedEmailGuard
}

// confirmedEmailGuard rejects actions that need a confirmed email (#355).
type confirmedEmailGuard interface {
	RequireConfirmed(ctx context.Context, accountId uuid.UUID) error
}

// WithEmailGuard makes publishing a public portfolio require a confirmed email.
func (s *PortfolioService) WithEmailGuard(guard confirmedEmailGuard) *PortfolioService {
	s.emailGuard = guard
	return s
}

func NewPortfolioService(
	profileRepo repositories.TrainerProfileRepository,
	socialLinkRepo repositories.TrainerSocialLinkRepository,
	tagRepo repositories.TrainerTagRepository,
	tagAssignRepo repositories.TrainerTagAssignmentRepository,
	galleryRepo repositories.TrainerGalleryAssetRepository,
	testimonialRepo repositories.TrainerTestimonialRepository,
	viewRepo repositories.ProfileViewRepository,
	slugHistoryRepo repositories.TrainerSlugHistoryRepository,
	statsRepo repositories.PortfolioStatsRepository,
	trainerRepo repositories.TrainerRepository,
	current interfaces.CurrentUserService,
	notification interfaces.NotificationService,
	cacheClient cache.Client,
	logger logging.UnifiedLogger,
) *PortfolioService {
	return &PortfolioService{
		profileRepo:     profileRepo,
		socialLinkRepo:  socialLinkRepo,
		tagRepo:         tagRepo,
		tagAssignRepo:   tagAssignRepo,
		galleryRepo:     galleryRepo,
		testimonialRepo: testimonialRepo,
		viewRepo:        viewRepo,
		slugHistoryRepo: slugHistoryRepo,
		statsRepo:       statsRepo,
		trainerRepo:     trainerRepo,
		current:         current,
		notification:    notification,
		cacheClient:     cacheClient,
		logger:          logger,
	}
}

// ---------------------------------------------------------------------------
// Trainer (authenticated) endpoints
// ---------------------------------------------------------------------------

func (s *PortfolioService) GetOrCreateProfile(ctx context.Context, lang string) (*dtos.TrainerProfileDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		// Profile not found — create one
		profile = entities.NewTrainerProfile(trainer.Id, trainer.FirstName, trainer.LastName)
		if createErr := s.profileRepo.Create(ctx, profile); createErr != nil {
			s.logger.ErrorContext(ctx, "Failed to create trainer profile",
				zap.String("trainer_id", trainer.Id.String()),
				zap.Error(createErr))
			return nil, createErr
		}
		s.logger.InfoContext(ctx, "Created new trainer profile",
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("profile_id", profile.Id.String()))
	}

	tagDtos := s.loadTagDtos(ctx, trainer.Id, lang)
	score := s.computeCompletionScore(ctx, trainer, profile)
	return s.ownProfileDto(trainer, profile, score, tagDtos), nil
}

func (s *PortfolioService) UpdateProfile(ctx context.Context, cmd *interfaces.UpdateProfileCommand, lang string) (*dtos.TrainerProfileDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get trainer profile for update",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	// Apply only non-nil fields
	if cmd.Headline != nil {
		profile.Headline = *cmd.Headline
	}
	if cmd.Bio != nil {
		profile.Bio = *cmd.Bio
	}
	if cmd.Phone != nil {
		profile.Phone = *cmd.Phone
	}
	if cmd.LocationCity != nil {
		profile.LocationCity = *cmd.LocationCity
	}
	if cmd.LocationCountry != nil {
		profile.LocationCountry = *cmd.LocationCountry
	}
	if cmd.YearsOfExperience != nil {
		profile.YearsOfExperience = *cmd.YearsOfExperience
	}
	if cmd.Certifications != nil {
		profile.Certifications = pq.StringArray(*cmd.Certifications)
	}
	if cmd.Languages != nil {
		profile.Languages = pq.StringArray(*cmd.Languages)
	}
	if cmd.WebsiteUrl != nil {
		profile.WebsiteUrl = *cmd.WebsiteUrl
	}
	if cmd.AcceptingClients != nil {
		profile.AcceptingClients = *cmd.AcceptingClients
	}
	if cmd.PricePerSession != nil {
		profile.PricePerSession = *cmd.PricePerSession
	}
	if cmd.PricePerMonth != nil {
		profile.PricePerMonth = *cmd.PricePerMonth
	}
	if cmd.PriceCurrency != nil {
		profile.PriceCurrency = *cmd.PriceCurrency
	}
	if cmd.SessionDurationMinutes != nil {
		profile.SessionDurationMinutes = *cmd.SessionDurationMinutes
	}

	// Validate updated fields
	profile.NormalizeForUpdate()
	if err := profile.ValidateForUpdate(); err != nil {
		return nil, err
	}

	profile.UpdatedAt = time.Now().UTC()

	if err := s.profileRepo.Update(ctx, profile); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update trainer profile",
			zap.String("profile_id", profile.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.syncTrainer(ctx, trainer)

	tagDtos := s.loadTagDtos(ctx, trainer.Id, lang)
	score := s.computeCompletionScore(ctx, trainer, profile)
	return s.ownProfileDto(trainer, profile, score, tagDtos), nil
}

func (s *PortfolioService) PublishProfile(ctx context.Context, publish bool) error {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	// #355: a public profile needs a proven email (against fake profiles).
	// Unpublishing is always allowed.
	if publish && s.emailGuard != nil {
		if err := s.emailGuard.RequireConfirmed(ctx, trainer.Id); err != nil {
			return err
		}
	}

	profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get trainer profile for publish",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}

	if publish {
		hasProfileImage := s.hasProfileImage(trainer)
		tagCount, _ := s.tagAssignRepo.CountByTrainerId(ctx, trainer.Id)
		if err := profile.ValidateForPublish(hasProfileImage, tagCount); err != nil {
			return err
		}
	}

	profile.IsPublished = publish
	profile.UpdatedAt = time.Now().UTC()

	if err := s.profileRepo.Update(ctx, profile); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update profile publish status",
			zap.String("profile_id", profile.Id.String()),
			zap.Error(err))
		return err
	}

	s.syncTrainer(ctx, trainer)

	s.logger.InfoContext(ctx, "Profile publish status updated",
		zap.String("profile_id", profile.Id.String()),
		zap.Bool("is_published", publish))
	return nil
}

func (s *PortfolioService) UpdateSlug(ctx context.Context, newSlug string) error {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get trainer profile for slug update",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}

	if err := profile.ValidateSlug(newSlug); err != nil {
		return err
	}

	exists, err := s.profileRepo.SlugExists(ctx, newSlug, &profile.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check slug uniqueness", zap.Error(err))
		return err
	}
	if exists {
		return apperrors.NewConflictError(apperrors.ErrSlugAlreadyTaken, "slug_already_taken")
	}

	// Save old slug to history for redirects
	oldSlug := profile.Slug
	if err := s.slugHistoryRepo.Create(ctx, trainer.Id, oldSlug); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save slug history",
			zap.String("old_slug", oldSlug),
			zap.Error(err))
		return err
	}

	profile.Slug = newSlug
	profile.UpdatedAt = time.Now().UTC()

	if err := s.profileRepo.Update(ctx, profile); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update profile slug",
			zap.String("profile_id", profile.Id.String()),
			zap.Error(err))
		return err
	}

	s.syncTrainer(ctx, trainer)

	s.logger.InfoContext(ctx, "Profile slug updated",
		zap.String("profile_id", profile.Id.String()),
		zap.String("old_slug", oldSlug),
		zap.String("new_slug", newSlug))
	return nil
}

func (s *PortfolioService) GetAnalytics(ctx context.Context) (*dtos.ProfileAnalyticsDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	now := time.Now().UTC()
	since7 := now.AddDate(0, 0, -7)
	since30 := now.AddDate(0, 0, -30)

	totalViews, err := s.viewRepo.CountByTrainerId(ctx, trainer.Id, nil)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to count total views", zap.Error(err))
		return nil, err
	}

	views7, err := s.viewRepo.CountByTrainerId(ctx, trainer.Id, &since7)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to count 7-day views", zap.Error(err))
		return nil, err
	}

	views30, err := s.viewRepo.CountByTrainerId(ctx, trainer.Id, &since30)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to count 30-day views", zap.Error(err))
		return nil, err
	}

	dailyViews, err := s.viewRepo.GetViewsByDay(ctx, trainer.Id, since30)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get daily views", zap.Error(err))
		return nil, err
	}

	dailyDtos := make([]dtos.DailyViewDto, 0, len(dailyViews))
	for _, dv := range dailyViews {
		dailyDtos = append(dailyDtos, dtos.DailyViewDto{
			Date:  dv.Date.Format("2006-01-02"),
			Count: dv.Count,
		})
	}

	return &dtos.ProfileAnalyticsDto{
		TotalViews:  totalViews,
		Views7Days:  views7,
		Views30Days: views30,
		DailyViews:  dailyDtos,
	}, nil
}

// ---------------------------------------------------------------------------
// Preview (authenticated, ignores is_published)
// ---------------------------------------------------------------------------

func (s *PortfolioService) GetPreviewProfile(ctx context.Context, lang string) (*dtos.PublicTrainerProfileDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer for preview", err)
		return nil, err
	}

	profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "profile_not_found")
	}

	// No is_published check — preview shows the profile regardless
	return s.buildPublicProfile(ctx, profile, lang, true)
}

// ---------------------------------------------------------------------------
// Public endpoints
// ---------------------------------------------------------------------------

func (s *PortfolioService) GetPublicProfile(ctx context.Context, slug, lang string) (*dtos.PublicTrainerProfileDto, error) {
	profile, err := s.profileRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "profile_not_found")
	}

	if !profile.IsPublished {
		return nil, apperrors.NewNotFoundError(apperrors.ErrProfileNotPublished, "profile_not_published")
	}

	return s.buildPublicProfile(ctx, profile, lang, false)
}

func (s *PortfolioService) GetPublicProfileById(ctx context.Context, trainerId uuid.UUID, lang string) (*dtos.PublicTrainerProfileDto, error) {
	profile, err := s.profileRepo.GetByTrainerId(ctx, trainerId)
	if err != nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "profile_not_found")
	}

	if !profile.IsPublished {
		return nil, apperrors.NewNotFoundError(apperrors.ErrProfileNotPublished, "profile_not_published")
	}

	return s.buildPublicProfile(ctx, profile, lang, false)
}

func (s *PortfolioService) RecordView(ctx context.Context, trainerId uuid.UUID, utmSource, utmMedium, utmCampaign string) {
	// Fire-and-forget goroutine so we don't block the response
	go func() {
		view := entities.NewProfileView(trainerId, utmSource, utmMedium, utmCampaign)
		if err := s.viewRepo.Create(ctx, view); err != nil {
			s.logger.ErrorContext(ctx, "Failed to record profile view",
				zap.String("trainer_id", trainerId.String()),
				zap.Error(err))
		}
	}()
}

func (s *PortfolioService) ResolveSlugRedirect(ctx context.Context, slug string) (string, error) {
	// First check if any profile currently has this slug
	profile, err := s.profileRepo.GetBySlug(ctx, slug)
	if err == nil && profile != nil {
		// Slug is current, no redirect needed
		return "", nil
	}

	// Check slug history
	trainerId, err := s.slugHistoryRepo.GetTrainerIdByOldSlug(ctx, slug)
	if err != nil || trainerId == nil {
		return "", apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "slug_not_found")
	}

	// Get current profile to find current slug
	currentProfile, err := s.profileRepo.GetByTrainerId(ctx, *trainerId)
	if err != nil {
		return "", apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "profile_not_found")
	}

	return currentProfile.Slug, nil
}

// ---------------------------------------------------------------------------
// Tags (public)
// ---------------------------------------------------------------------------

func (s *PortfolioService) GetAllTags(ctx context.Context, lang string) ([]dtos.TrainerTagDto, error) {
	tags, err := s.tagRepo.GetAll(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get all tags", zap.Error(err))
		return nil, err
	}
	return dtos.ToTrainerTagDtos(tags, lang), nil
}

// ---------------------------------------------------------------------------
// Tag assignments (trainer)
// ---------------------------------------------------------------------------

func (s *PortfolioService) SetTags(ctx context.Context, tagIds []uuid.UUID) error {
	if len(tagIds) > maxTags {
		return apperrors.NewValidationError(apperrors.ErrTagLimitReached, "tag_limit_reached", map[string]interface{}{
			"max": maxTags,
		})
	}

	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	// Validate all tag IDs exist
	if len(tagIds) > 0 {
		foundTags, err := s.tagRepo.GetByIds(ctx, tagIds)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to validate tag IDs", zap.Error(err))
			return err
		}
		if len(foundTags) != len(tagIds) {
			return apperrors.NewNotFoundError(apperrors.ErrTagNotFound, "tag_not_found")
		}
	}

	if err := s.tagAssignRepo.ReplaceAll(ctx, trainer.Id, tagIds); err != nil {
		s.logger.ErrorContext(ctx, "Failed to replace tag assignments",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}

	// Bump profile updated_at so the sync cursor picks up the tag change on next mobile sync.
	if profile, err := s.profileRepo.GetByTrainerId(ctx, trainer.Id); err == nil && profile != nil {
		profile.UpdatedAt = time.Now().UTC()
		if updateErr := s.profileRepo.Update(ctx, profile); updateErr != nil {
			s.logger.WarnContext(ctx, "Failed to bump profile updated_at after tag change",
				zap.String("trainer_id", trainer.Id.String()),
				zap.Error(updateErr))
		}
	}

	s.syncTrainer(ctx, trainer)

	s.logger.InfoContext(ctx, "Trainer tags updated",
		zap.String("trainer_id", trainer.Id.String()),
		zap.Int("tag_count", len(tagIds)))
	return nil
}

// ---------------------------------------------------------------------------
// Social links (trainer)
// ---------------------------------------------------------------------------

func (s *PortfolioService) AddSocialLink(ctx context.Context, platform, url string) (*dtos.TrainerSocialLinkDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	count, err := s.socialLinkRepo.CountByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to count social links", zap.Error(err))
		return nil, err
	}
	if count >= maxSocialLinks {
		return nil, apperrors.NewValidationError(apperrors.ErrSocialLinkLimitReached, "social_link_limit_reached", map[string]interface{}{
			"max": maxSocialLinks,
		})
	}

	exists, err := s.socialLinkRepo.PlatformExists(ctx, trainer.Id, platform, nil)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check platform existence", zap.Error(err))
		return nil, err
	}
	if exists {
		return nil, apperrors.NewConflictError(apperrors.ErrPlatformAlreadyLinked, "platform_already_linked")
	}

	link, err := entities.NewTrainerSocialLink(trainer.Id, platform, url)
	if err != nil {
		return nil, err
	}

	if err := s.socialLinkRepo.Create(ctx, link); err != nil {
		s.logger.ErrorContext(ctx, "Failed to create social link",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.syncTrainer(ctx, trainer)

	return dtos.ToTrainerSocialLinkDto(link), nil
}

func (s *PortfolioService) UpdateSocialLink(ctx context.Context, id uuid.UUID, url string) (*dtos.TrainerSocialLinkDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	link, err := s.socialLinkRepo.GetById(ctx, id)
	if err != nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrSocialLinkNotFound, "social_link_not_found")
	}

	if link.TrainerId != trainer.Id {
		return nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "not_owner")
	}

	if err := link.UpdateUrl(url); err != nil {
		return nil, err
	}

	if err := s.socialLinkRepo.Update(ctx, link); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update social link",
			zap.String("link_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	s.syncTrainer(ctx, trainer)

	return dtos.ToTrainerSocialLinkDto(link), nil
}

func (s *PortfolioService) DeleteSocialLink(ctx context.Context, id uuid.UUID) error {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	link, err := s.socialLinkRepo.GetById(ctx, id)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrSocialLinkNotFound, "social_link_not_found")
	}

	if link.TrainerId != trainer.Id {
		return apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "not_owner")
	}

	if err := s.socialLinkRepo.Delete(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete social link",
			zap.String("link_id", id.String()),
			zap.Error(err))
		return err
	}

	s.syncTrainer(ctx, trainer)

	return nil
}

func (s *PortfolioService) GetSocialLinks(ctx context.Context) ([]dtos.TrainerSocialLinkDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	links, err := s.socialLinkRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get social links",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	return dtos.ToTrainerSocialLinkDtos(links), nil
}

// ---------------------------------------------------------------------------
// Gallery (trainer)
// ---------------------------------------------------------------------------

func (s *PortfolioService) AddGalleryAsset(ctx context.Context, assetUrl, assetType, caption string) (*dtos.TrainerGalleryAssetDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	count, err := s.galleryRepo.CountByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to count gallery assets", zap.Error(err))
		return nil, err
	}
	if count >= maxGalleryAssets {
		return nil, apperrors.NewValidationError(apperrors.ErrGalleryLimitReached, "gallery_limit_reached", map[string]interface{}{
			"max": maxGalleryAssets,
		})
	}

	// New asset goes to the end
	sortOrder := count

	asset, err := entities.NewTrainerGalleryAsset(trainer.Id, assetUrl, entities.GalleryAssetType(assetType), sortOrder, caption)
	if err != nil {
		return nil, err
	}

	if err := s.galleryRepo.Create(ctx, asset); err != nil {
		s.logger.ErrorContext(ctx, "Failed to create gallery asset",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.syncTrainer(ctx, trainer)

	return dtos.ToTrainerGalleryAssetDto(asset), nil
}

func (s *PortfolioService) DeleteGalleryAsset(ctx context.Context, id uuid.UUID) error {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	asset, err := s.galleryRepo.GetById(ctx, id)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrGalleryAssetNotFound, "gallery_asset_not_found")
	}

	if asset.TrainerId != trainer.Id {
		return apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "not_owner")
	}

	if err := s.galleryRepo.Delete(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete gallery asset",
			zap.String("asset_id", id.String()),
			zap.Error(err))
		return err
	}

	s.syncTrainer(ctx, trainer)

	return nil
}

func (s *PortfolioService) ReorderGallery(ctx context.Context, orderedIds []uuid.UUID) error {
	if len(orderedIds) == 0 {
		return apperrors.NewValidationError(apperrors.ErrRequiredField, "ordered_ids_empty", map[string]interface{}{"field": "ordered_ids"})
	}

	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	if err := s.galleryRepo.UpdateSortOrders(ctx, trainer.Id, orderedIds); err != nil {
		s.logger.ErrorContext(ctx, "Failed to reorder gallery",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return err
	}

	s.syncTrainer(ctx, trainer)

	return nil
}

func (s *PortfolioService) GetGalleryAssets(ctx context.Context) ([]dtos.TrainerGalleryAssetDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	assets, err := s.galleryRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get gallery assets",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	return dtos.ToTrainerGalleryAssetDtos(assets), nil
}

// ---------------------------------------------------------------------------
// Testimonials (trainer)
// ---------------------------------------------------------------------------

func (s *PortfolioService) AddTestimonial(ctx context.Context, clientName, quote, photoUrl string) (*dtos.TrainerTestimonialDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	count, err := s.testimonialRepo.CountByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to count testimonials", zap.Error(err))
		return nil, err
	}
	if count >= maxTestimonials {
		return nil, apperrors.NewValidationError(apperrors.ErrTestimonialLimitReached, "testimonial_limit_reached", map[string]interface{}{
			"max": maxTestimonials,
		})
	}

	sortOrder := count

	testimonial, err := entities.NewTrainerTestimonial(trainer.Id, clientName, quote, photoUrl, sortOrder)
	if err != nil {
		return nil, err
	}

	if err := s.testimonialRepo.Create(ctx, testimonial); err != nil {
		s.logger.ErrorContext(ctx, "Failed to create testimonial",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.syncTrainer(ctx, trainer)

	return dtos.ToTrainerTestimonialDto(testimonial), nil
}

func (s *PortfolioService) UpdateTestimonial(ctx context.Context, id uuid.UUID, clientName, quote, photoUrl string) (*dtos.TrainerTestimonialDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	testimonial, err := s.testimonialRepo.GetById(ctx, id)
	if err != nil {
		return nil, apperrors.NewNotFoundError(apperrors.ErrTestimonialNotFound, "testimonial_not_found")
	}

	if testimonial.TrainerId != trainer.Id {
		return nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "not_owner")
	}

	testimonial.ClientName = clientName
	testimonial.Quote = quote
	testimonial.PhotoUrl = photoUrl
	testimonial.UpdatedAt = time.Now().UTC()

	if err := s.testimonialRepo.Update(ctx, testimonial); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update testimonial",
			zap.String("testimonial_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	s.syncTrainer(ctx, trainer)

	return dtos.ToTrainerTestimonialDto(testimonial), nil
}

func (s *PortfolioService) DeleteTestimonial(ctx context.Context, id uuid.UUID) error {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return err
	}

	testimonial, err := s.testimonialRepo.GetById(ctx, id)
	if err != nil {
		return apperrors.NewNotFoundError(apperrors.ErrTestimonialNotFound, "testimonial_not_found")
	}

	if testimonial.TrainerId != trainer.Id {
		return apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "not_owner")
	}

	if err := s.testimonialRepo.Delete(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete testimonial",
			zap.String("testimonial_id", id.String()),
			zap.Error(err))
		return err
	}

	s.syncTrainer(ctx, trainer)

	return nil
}

func (s *PortfolioService) GetTestimonials(ctx context.Context) ([]dtos.TrainerTestimonialDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	testimonials, err := s.testimonialRepo.GetByTrainerId(ctx, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get testimonials",
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
		return nil, err
	}

	return dtos.ToTrainerTestimonialDtos(testimonials), nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (s *PortfolioService) buildPublicProfile(ctx context.Context, profile *entities.TrainerProfile, lang string, includeInternal bool) (*dtos.PublicTrainerProfileDto, error) {
	// Load trainer for name and profile image (public lookup, not auth-dependent)
	trainer, err := s.trainerRepo.GetByTrainerId(ctx, profile.TrainerId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to load trainer for public profile",
			zap.String("trainer_id", profile.TrainerId.String()),
			zap.Error(err))
		return nil, apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer_not_found")
	}

	if trainer.IsInternal && !includeInternal {
		return nil, apperrors.NewNotFoundError(apperrors.ErrProfileNotFound, "profile_not_found")
	}

	tags, err := s.tagAssignRepo.GetTagsByTrainerId(ctx, profile.TrainerId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to load tags for public profile", zap.Error(err))
		tags = []entities.TrainerTag{}
	}

	socialLinks, err := s.socialLinkRepo.GetByTrainerId(ctx, profile.TrainerId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to load social links for public profile", zap.Error(err))
		socialLinks = []entities.TrainerSocialLink{}
	}

	gallery, err := s.galleryRepo.GetByTrainerId(ctx, profile.TrainerId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to load gallery for public profile", zap.Error(err))
		gallery = []entities.TrainerGalleryAsset{}
	}

	testimonials, err := s.testimonialRepo.GetByTrainerId(ctx, profile.TrainerId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to load testimonials for public profile", zap.Error(err))
		testimonials = []entities.TrainerTestimonial{}
	}

	stats := s.getCachedStats(ctx, profile.TrainerId)

	trainerName := trainer.FirstName + " " + trainer.LastName
	profileImageUrl := ""
	coverImageUrl := ""
	memberSince := trainer.CreatedAt
	if trainer.Account != nil {
		for _, asset := range trainer.Account.Assets {
			switch asset.Type {
			case valueobjects.AccountAssetTypeProfileImage:
				profileImageUrl = asset.Url
			case valueobjects.AccountAssetTypeCoverImage:
				coverImageUrl = asset.Url
			}
		}
	}

	return &dtos.PublicTrainerProfileDto{
		TrainerId:              profile.TrainerId,
		TrainerName:            trainerName,
		ProfileImageUrl:        profileImageUrl,
		CoverImageUrl:          coverImageUrl,
		Slug:                   profile.Slug,
		Headline:               profile.Headline,
		Bio:                    profile.Bio,
		Phone:                  profile.Phone,
		LocationCity:           profile.LocationCity,
		LocationCountry:        profile.LocationCountry,
		YearsOfExperience:      profile.YearsOfExperience,
		Certifications:         stringArrayToSlice(profile.Certifications),
		Languages:              stringArrayToSlice(profile.Languages),
		WebsiteUrl:             profile.WebsiteUrl,
		AcceptingClients:       profile.AcceptingClients,
		PricePerSession:        profile.PricePerSession,
		PricePerMonth:          profile.PricePerMonth,
		PriceCurrency:          profile.PriceCurrency,
		SessionDurationMinutes: profile.SessionDurationMinutes,
		IsVerified:             profile.IsVerified,
		MemberSince:            memberSince,
		Tags:                   dtos.ToTrainerTagDtos(tags, lang),
		SocialLinks:            dtos.ToTrainerSocialLinkDtos(socialLinks),
		Gallery:                dtos.ToTrainerGalleryAssetDtos(gallery),
		Testimonials:           dtos.ToTrainerTestimonialDtos(testimonials),
		Stats:                  stats,
	}, nil
}

func (s *PortfolioService) getCachedStats(ctx context.Context, trainerId uuid.UUID) dtos.PortfolioStatsDto {
	cacheKey := fmt.Sprintf("portfolio_stats:%s", trainerId.String())

	cached, err := s.cacheClient.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var stats dtos.PortfolioStatsDto
		if json.Unmarshal([]byte(cached), &stats) == nil {
			return stats
		}
	}

	// Compute stats
	totalClients, _ := s.statsRepo.GetTotalClientsTrained(ctx, trainerId)
	totalWorkouts, _ := s.statsRepo.GetTotalWorkoutsSupervised(ctx, trainerId)
	activeRoutines, _ := s.statsRepo.GetActiveRoutines(ctx, trainerId)
	totalViews, _ := s.viewRepo.CountByTrainerId(ctx, trainerId, nil)

	stats := dtos.PortfolioStatsDto{
		TotalClientsTrained:     totalClients,
		TotalWorkoutsSupervised: totalWorkouts,
		ActiveRoutines:          activeRoutines,
		TotalViews:              totalViews,
	}

	// Cache the result
	data, err := json.Marshal(stats)
	if err == nil {
		_ = s.cacheClient.Set(ctx, cacheKey, string(data), portfolioStatsCacheTTL)
	}

	return stats
}

func (s *PortfolioService) computeCompletionScore(ctx context.Context, trainer *entities.Trainer, profile *entities.TrainerProfile) int {
	hasProfileImage := s.hasProfileImage(trainer)
	tagCount, _ := s.tagAssignRepo.CountByTrainerId(ctx, trainer.Id)
	socialLinkCount, _ := s.socialLinkRepo.CountByTrainerId(ctx, trainer.Id)
	galleryCount, _ := s.galleryRepo.CountByTrainerId(ctx, trainer.Id)
	testimonialCount, _ := s.testimonialRepo.CountByTrainerId(ctx, trainer.Id)
	return profile.CompletionScore(hasProfileImage, tagCount, socialLinkCount, galleryCount, testimonialCount)
}

func (s *PortfolioService) loadTagDtos(ctx context.Context, trainerId uuid.UUID, lang string) []dtos.TrainerTagDto {
	tags, err := s.tagAssignRepo.GetTagsByTrainerId(ctx, trainerId)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to load tags for trainer profile, returning empty list",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return []dtos.TrainerTagDto{}
	}
	return dtos.ToTrainerTagDtos(tags, lang)
}

// ownProfileDto builds the trainer's own portfolio response, including the
// publish-readiness flag that only the owner needs.
func (s *PortfolioService) ownProfileDto(trainer *entities.Trainer, profile *entities.TrainerProfile, score int, tags []dtos.TrainerTagDto) *dtos.TrainerProfileDto {
	dto := dtos.ToTrainerProfileDto(profile, score, tags, s.coverImageURL(trainer))
	hasImage := s.hasProfileImage(trainer)
	dto.HasProfileImage = &hasImage
	return dto
}

func (s *PortfolioService) hasProfileImage(trainer *entities.Trainer) bool {
	if trainer.Account == nil {
		return false
	}
	for _, asset := range trainer.Account.Assets {
		if asset.Type == valueobjects.AccountAssetTypeProfileImage {
			return true
		}
	}
	return false
}

// coverImageURL returns the trainer's cover image URL, or "" if none is set.
func (s *PortfolioService) coverImageURL(trainer *entities.Trainer) string {
	if trainer.Account == nil {
		return ""
	}
	for _, asset := range trainer.Account.Assets {
		if asset.Type == valueobjects.AccountAssetTypeCoverImage {
			return asset.Url
		}
	}
	return ""
}

func (s *PortfolioService) syncTrainer(ctx context.Context, trainer *entities.Trainer) {
	if trainer.Account == nil {
		return
	}
	_ = s.notification.SilentSync(ctx, uuid.UUIDs{trainer.Account.Id}, SyncPortfolio)
}

// stringArrayToSlice converts pq.StringArray (which may be nil) to a non-nil string slice for JSON.
func stringArrayToSlice(arr []string) []string {
	if arr == nil {
		return []string{}
	}
	return arr
}
