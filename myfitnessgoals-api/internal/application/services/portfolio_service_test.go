package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// ---------------------------------------------------------------------------
// Stub: logger
// ---------------------------------------------------------------------------

type portfolioTestLogger struct{}

func (l *portfolioTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *portfolioTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *portfolioTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *portfolioTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *portfolioTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *portfolioTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *portfolioTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *portfolioTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *portfolioTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// ---------------------------------------------------------------------------
// Stub: CurrentUserService
// ---------------------------------------------------------------------------

type stubPortfolioCurrentUserService struct {
	trainer *entities.Trainer
	err     error
}

func (s *stubPortfolioCurrentUserService) Get(_ context.Context) (*shared.CurrentUser, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.trainer != nil {
		return &shared.CurrentUser{Id: s.trainer.Id, Type: entities.TrainerAccount}, nil
	}
	return nil, errors.New("no user")
}

func (s *stubPortfolioCurrentUserService) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.trainer, nil
}

func (s *stubPortfolioCurrentUserService) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, errors.New("not a client")
}

// ---------------------------------------------------------------------------
// Stub: NotificationService
// ---------------------------------------------------------------------------

type stubPortfolioNotificationService struct{}

func (n *stubPortfolioNotificationService) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	return nil
}
func (n *stubPortfolioNotificationService) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}
func (n *stubPortfolioNotificationService) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (n *stubPortfolioNotificationService) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}
func (n *stubPortfolioNotificationService) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (n *stubPortfolioNotificationService) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

// ---------------------------------------------------------------------------
// Stub: cache.Client
// ---------------------------------------------------------------------------

type portfolioCacheClient struct {
	store map[string]string
}

func newPortfolioCacheClient() *portfolioCacheClient {
	return &portfolioCacheClient{store: make(map[string]string)}
}

func (c *portfolioCacheClient) Set(_ context.Context, key string, value any, _ time.Duration) error {
	if s, ok := value.(string); ok {
		c.store[key] = s
	}
	return nil
}

func (c *portfolioCacheClient) Get(_ context.Context, key string) (string, error) {
	v, ok := c.store[key]
	if !ok {
		return "", errors.New("cache miss")
	}
	return v, nil
}

func (c *portfolioCacheClient) Remove(_ context.Context, key string) error {
	delete(c.store, key)
	return nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerProfileRepository
// ---------------------------------------------------------------------------

type stubProfileRepo struct {
	profile      *entities.TrainerProfile
	syncProfiles []entities.TrainerProfile
	byTrainerIds map[uuid.UUID]*entities.TrainerProfile
	byTrainerErr error
	getErr       error
	createErr    error
	updateErr    error
	updateCalls  int
	slugExists   bool
	slugErr      error
}

func (r *stubProfileRepo) Create(_ context.Context, p *entities.TrainerProfile) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.profile = p
	return nil
}

func (r *stubProfileRepo) Update(_ context.Context, _ *entities.TrainerProfile) error {
	r.updateCalls++
	return r.updateErr
}

func (r *stubProfileRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.TrainerProfile, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.profile, nil
}

func (r *stubProfileRepo) GetBySlug(_ context.Context, slug string) (*entities.TrainerProfile, error) {
	if r.profile != nil && r.profile.Slug == slug {
		return r.profile, nil
	}
	return nil, errors.New("not found")
}

func (r *stubProfileRepo) GetPublishedByTrainerIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	return map[uuid.UUID]*entities.TrainerProfile{}, nil
}

func (r *stubProfileRepo) GetByTrainerIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	if r.byTrainerErr != nil {
		return nil, r.byTrainerErr
	}
	if r.byTrainerIds != nil {
		return r.byTrainerIds, nil
	}
	return map[uuid.UUID]*entities.TrainerProfile{}, nil
}

func (r *stubProfileRepo) SlugExists(_ context.Context, _ string, _ *uuid.UUID) (bool, error) {
	return r.slugExists, r.slugErr
}

func (r *stubProfileRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *stubProfileRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.TrainerProfile, error) {
	return r.syncProfiles, nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerSocialLinkRepository
// ---------------------------------------------------------------------------

type stubSocialLinkRepo struct {
	links          []entities.TrainerSocialLink
	count          int
	platformExists bool
	createErr      error
	byIdLink       *entities.TrainerSocialLink
}

func (r *stubSocialLinkRepo) Create(_ context.Context, link *entities.TrainerSocialLink) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.links = append(r.links, *link)
	return nil
}

func (r *stubSocialLinkRepo) Update(_ context.Context, _ *entities.TrainerSocialLink) error {
	return nil
}

func (r *stubSocialLinkRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func (r *stubSocialLinkRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) ([]entities.TrainerSocialLink, error) {
	return r.links, nil
}

func (r *stubSocialLinkRepo) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainerSocialLink, error) {
	if r.byIdLink != nil {
		return r.byIdLink, nil
	}
	return nil, errors.New("not found")
}

func (r *stubSocialLinkRepo) CountByTrainerId(_ context.Context, _ uuid.UUID) (int, error) {
	return r.count, nil
}

func (r *stubSocialLinkRepo) PlatformExists(_ context.Context, _ uuid.UUID, _ string, _ *uuid.UUID) (bool, error) {
	return r.platformExists, nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerTagRepository
// ---------------------------------------------------------------------------

type stubTagRepo struct {
	tags []entities.TrainerTag
}

func (r *stubTagRepo) Create(_ context.Context, _ *entities.TrainerTag) error  { return nil }
func (r *stubTagRepo) Update(_ context.Context, _ *entities.TrainerTag) error  { return nil }
func (r *stubTagRepo) Delete(_ context.Context, _ uuid.UUID) error             { return nil }
func (r *stubTagRepo) GetAll(_ context.Context) ([]entities.TrainerTag, error) { return r.tags, nil }
func (r *stubTagRepo) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainerTag, error) {
	return nil, errors.New("not found")
}

func (r *stubTagRepo) GetByIds(_ context.Context, ids []uuid.UUID) ([]entities.TrainerTag, error) {
	// Return one tag per requested ID (simulating all found)
	result := make([]entities.TrainerTag, 0, len(ids))
	for _, id := range ids {
		result = append(result, entities.TrainerTag{Id: id})
	}
	return result, nil
}

func (r *stubTagRepo) SlugExists(_ context.Context, _ string, _ *uuid.UUID) (bool, error) {
	return false, nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerTagAssignmentRepository
// ---------------------------------------------------------------------------

type stubTagAssignRepo struct {
	count      int
	replaceErr error
}

func (r *stubTagAssignRepo) ReplaceAll(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
	return r.replaceErr
}

func (r *stubTagAssignRepo) GetTagsByTrainerId(_ context.Context, _ uuid.UUID) ([]entities.TrainerTag, error) {
	return nil, nil
}

func (r *stubTagAssignRepo) GetTagsByTrainerIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID][]entities.TrainerTag, error) {
	return map[uuid.UUID][]entities.TrainerTag{}, nil
}

func (r *stubTagAssignRepo) CountByTrainerId(_ context.Context, _ uuid.UUID) (int, error) {
	return r.count, nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerGalleryAssetRepository
// ---------------------------------------------------------------------------

type stubGalleryRepo struct {
	count     int
	createErr error
	byIdAsset *entities.TrainerGalleryAsset
	assets    []entities.TrainerGalleryAsset
}

func (r *stubGalleryRepo) Create(_ context.Context, _ *entities.TrainerGalleryAsset) error {
	return r.createErr
}

func (r *stubGalleryRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func (r *stubGalleryRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) ([]entities.TrainerGalleryAsset, error) {
	return r.assets, nil
}

func (r *stubGalleryRepo) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainerGalleryAsset, error) {
	if r.byIdAsset != nil {
		return r.byIdAsset, nil
	}
	return nil, errors.New("not found")
}

func (r *stubGalleryRepo) CountByTrainerId(_ context.Context, _ uuid.UUID) (int, error) {
	return r.count, nil
}

func (r *stubGalleryRepo) UpdateSortOrders(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
	return nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerTestimonialRepository
// ---------------------------------------------------------------------------

type stubTestimonialRepo struct {
	count        int
	createErr    error
	byIdItem     *entities.TrainerTestimonial
	testimonials []entities.TrainerTestimonial
}

func (r *stubTestimonialRepo) Create(_ context.Context, _ *entities.TrainerTestimonial) error {
	return r.createErr
}

func (r *stubTestimonialRepo) Update(_ context.Context, _ *entities.TrainerTestimonial) error {
	return nil
}

func (r *stubTestimonialRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func (r *stubTestimonialRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) ([]entities.TrainerTestimonial, error) {
	return r.testimonials, nil
}

func (r *stubTestimonialRepo) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainerTestimonial, error) {
	if r.byIdItem != nil {
		return r.byIdItem, nil
	}
	return nil, errors.New("not found")
}

func (r *stubTestimonialRepo) CountByTrainerId(_ context.Context, _ uuid.UUID) (int, error) {
	return r.count, nil
}

// ---------------------------------------------------------------------------
// Stub: ProfileViewRepository
// ---------------------------------------------------------------------------

type stubViewRepo struct {
	totalViews int64
	dailyViews []repositories.DailyViewCount
}

func (r *stubViewRepo) Create(_ context.Context, _ *entities.ProfileView) error { return nil }
func (r *stubViewRepo) CountByTrainerId(_ context.Context, _ uuid.UUID, _ *time.Time) (int64, error) {
	return r.totalViews, nil
}
func (r *stubViewRepo) GetViewsByDay(_ context.Context, _ uuid.UUID, _ time.Time) ([]repositories.DailyViewCount, error) {
	return r.dailyViews, nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerSlugHistoryRepository
// ---------------------------------------------------------------------------

type stubSlugHistoryRepo struct {
	createErr error
	trainerId *uuid.UUID
}

func (r *stubSlugHistoryRepo) Create(_ context.Context, _ uuid.UUID, _ string) error {
	return r.createErr
}

func (r *stubSlugHistoryRepo) GetTrainerIdByOldSlug(_ context.Context, _ string) (*uuid.UUID, error) {
	if r.trainerId != nil {
		return r.trainerId, nil
	}
	return nil, errors.New("not found")
}

// ---------------------------------------------------------------------------
// Stub: PortfolioStatsRepository
// ---------------------------------------------------------------------------

type stubStatsRepo struct {
	totalClients   int64
	totalWorkouts  int64
	activeRoutines int64
}

func (r *stubStatsRepo) GetTotalClientsTrained(_ context.Context, _ uuid.UUID) (int64, error) {
	return r.totalClients, nil
}
func (r *stubStatsRepo) GetTotalWorkoutsSupervised(_ context.Context, _ uuid.UUID) (int64, error) {
	return r.totalWorkouts, nil
}
func (r *stubStatsRepo) GetActiveRoutines(_ context.Context, _ uuid.UUID) (int64, error) {
	return r.activeRoutines, nil
}

// ---------------------------------------------------------------------------
// Stub: TrainerRepository (for public profile lookup)
// ---------------------------------------------------------------------------

type stubPortfolioTrainerRepo struct {
	trainer *entities.Trainer
	err     error
}

func (r *stubPortfolioTrainerRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}
func (r *stubPortfolioTrainerRepo) Create(_ context.Context, _ *entities.Trainer) error { return nil }
func (r *stubPortfolioTrainerRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}
func (r *stubPortfolioTrainerRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.trainer, nil
}
func (r *stubPortfolioTrainerRepo) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}
func (r *stubPortfolioTrainerRepo) Delete(_ context.Context, _ uuid.UUID) error         { return nil }
func (r *stubPortfolioTrainerRepo) Update(_ context.Context, _ *entities.Trainer) error { return nil }
func (r *stubPortfolioTrainerRepo) CountTotal(_ context.Context) (int64, error)         { return 0, nil }
func (r *stubPortfolioTrainerRepo) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (r *stubPortfolioTrainerRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (r *stubPortfolioTrainerRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}
func (r *stubPortfolioTrainerRepo) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Helper: build test fixtures
// ---------------------------------------------------------------------------

var (
	fixedTrainerId = uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	fixedAccountId = uuid.MustParse("11111111-2222-3333-4444-555555555555")
)

func newPortfolioTestTrainer(withProfileImage bool) *entities.Trainer {
	assets := []entities.AccountAsset{}
	if withProfileImage {
		assets = append(assets,
			entities.AccountAsset{
				Id:        uuid.New(),
				AccountId: fixedAccountId,
				Url:       "https://cdn.example.com/pic.jpg",
				Type:      valueobjects.AccountAssetTypeProfileImage,
			},
			entities.AccountAsset{
				Id:        uuid.New(),
				AccountId: fixedAccountId,
				Url:       "https://cdn.example.com/cover.jpg",
				Type:      valueobjects.AccountAssetTypeCoverImage,
			},
		)
	}
	return &entities.Trainer{
		Id:        fixedTrainerId,
		FirstName: "John",
		LastName:  "Doe",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Account: &entities.Account{
			Id:     fixedAccountId,
			Type:   entities.TrainerAccount,
			Assets: assets,
		},
	}
}

func newExistingProfile(trainerId uuid.UUID) *entities.TrainerProfile {
	return &entities.TrainerProfile{
		Id:             uuid.New(),
		TrainerId:      trainerId,
		Slug:           "john-doe-ab12",
		Headline:       "Expert trainer",
		Bio:            "I have been training for 10 years.",
		IsPublished:    false,
		Certifications: pq.StringArray{},
		Languages:      pq.StringArray{},
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
}

type portfolioTestDeps struct {
	profileRepo     *stubProfileRepo
	socialLinkRepo  *stubSocialLinkRepo
	tagRepo         *stubTagRepo
	tagAssignRepo   *stubTagAssignRepo
	galleryRepo     *stubGalleryRepo
	testimonialRepo *stubTestimonialRepo
	viewRepo        *stubViewRepo
	slugHistoryRepo *stubSlugHistoryRepo
	statsRepo       *stubStatsRepo
	trainerRepo     *stubPortfolioTrainerRepo
	currentUser     *stubPortfolioCurrentUserService
	notification    *stubPortfolioNotificationService
	cache           *portfolioCacheClient
	logger          *portfolioTestLogger
}

func setupPortfolioTest() (*PortfolioService, *portfolioTestDeps) {
	deps := &portfolioTestDeps{
		profileRepo:     &stubProfileRepo{getErr: errors.New("not found")},
		socialLinkRepo:  &stubSocialLinkRepo{},
		tagRepo:         &stubTagRepo{},
		tagAssignRepo:   &stubTagAssignRepo{},
		galleryRepo:     &stubGalleryRepo{},
		testimonialRepo: &stubTestimonialRepo{},
		viewRepo:        &stubViewRepo{},
		slugHistoryRepo: &stubSlugHistoryRepo{},
		statsRepo:       &stubStatsRepo{},
		trainerRepo:     &stubPortfolioTrainerRepo{trainer: newPortfolioTestTrainer(true)},
		currentUser:     &stubPortfolioCurrentUserService{trainer: newPortfolioTestTrainer(true)},
		notification:    &stubPortfolioNotificationService{},
		cache:           newPortfolioCacheClient(),
		logger:          &portfolioTestLogger{},
	}

	svc := &PortfolioService{
		profileRepo:     deps.profileRepo,
		socialLinkRepo:  deps.socialLinkRepo,
		tagRepo:         deps.tagRepo,
		tagAssignRepo:   deps.tagAssignRepo,
		galleryRepo:     deps.galleryRepo,
		testimonialRepo: deps.testimonialRepo,
		viewRepo:        deps.viewRepo,
		slugHistoryRepo: deps.slugHistoryRepo,
		statsRepo:       deps.statsRepo,
		trainerRepo:     deps.trainerRepo,
		current:         deps.currentUser,
		notification:    deps.notification,
		cacheClient:     deps.cache,
		logger:          deps.logger,
	}

	return svc, deps
}

// ---------------------------------------------------------------------------
// Tests: GetOrCreateProfile
// ---------------------------------------------------------------------------

func TestGetOrCreateProfile_CreatesNewProfile(t *testing.T) {
	svc, deps := setupPortfolioTest()
	// profileRepo.getErr is already set to "not found" by default

	result, err := svc.GetOrCreateProfile(context.Background(), "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, fixedTrainerId, result.TrainerId)
	// Should have created a profile in the repo
	assert.NotNil(t, deps.profileRepo.profile)
}

func TestGetOrCreateProfile_ReturnsExistingProfile(t *testing.T) {
	svc, deps := setupPortfolioTest()
	existingProfile := newExistingProfile(fixedTrainerId)
	deps.profileRepo.profile = existingProfile
	deps.profileRepo.getErr = nil

	result, err := svc.GetOrCreateProfile(context.Background(), "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, existingProfile.Id, result.Id)
	assert.Equal(t, existingProfile.Slug, result.Slug)
}

// #387: the editor needs to know about the profile photo before publishing.
func TestGetOrCreateProfile_ReportsProfileImage(t *testing.T) {
	for _, hasImage := range []bool{true, false} {
		svc, deps := setupPortfolioTest()
		deps.profileRepo.profile = newExistingProfile(fixedTrainerId)
		deps.profileRepo.getErr = nil
		deps.currentUser.trainer = newPortfolioTestTrainer(hasImage)

		result, err := svc.GetOrCreateProfile(context.Background(), "en")

		require.NoError(t, err)
		require.NotNil(t, result.HasProfileImage)
		assert.Equal(t, hasImage, *result.HasProfileImage)
	}
}

// ---------------------------------------------------------------------------
// Tests: PublishProfile
// ---------------------------------------------------------------------------

func TestPublishProfile_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.Bio = "I have been training for 10 years."
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	// Trainer has a profile image (default in setupPortfolioTest)
	// Tags > 0
	deps.tagAssignRepo.count = 3

	err := svc.PublishProfile(context.Background(), true)

	require.NoError(t, err)
	assert.True(t, profile.IsPublished)
}

func TestPublishProfile_MissingBio(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.Bio = ""
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.tagAssignRepo.count = 3

	err := svc.PublishProfile(context.Background(), true)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, "portfolio_publish_requirements", appErr.Message)
	assert.Equal(t, map[string]interface{}{"bio": "bio_required"}, appErr.Fields)
	assert.False(t, profile.IsPublished)
}

// #387: an empty portfolio must report every missing requirement in one
// translatable error, not only the first one.
func TestPublishProfile_AllRequirementsMissing(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.Bio = ""
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.tagAssignRepo.count = 0
	deps.currentUser.trainer = newPortfolioTestTrainer(false)

	err := svc.PublishProfile(context.Background(), true)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
	assert.Equal(t, "portfolio_publish_requirements", appErr.Message)
	assert.Equal(t, map[string]interface{}{
		"bio":           "bio_required",
		"profile_image": "profile_image_required",
		"tags":          "tags_required",
	}, appErr.Fields)
	assert.False(t, profile.IsPublished)
}

func TestPublishProfile_MissingProfileImage(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.Bio = "A valid bio"
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.tagAssignRepo.count = 3
	// Trainer WITHOUT profile image
	deps.currentUser.trainer = newPortfolioTestTrainer(false)

	err := svc.PublishProfile(context.Background(), true)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
	assert.NotNil(t, appErr.Fields["profile_image"])
}

func TestPublishProfile_MissingTags(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.Bio = "A valid bio"
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	// Tags = 0
	deps.tagAssignRepo.count = 0

	err := svc.PublishProfile(context.Background(), true)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.NotNil(t, appErr.Fields["tags"])
}

// ---------------------------------------------------------------------------
// Tests: UpdateSlug
// ---------------------------------------------------------------------------

func TestUpdateSlug_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.profileRepo.slugExists = false

	oldSlug := profile.Slug

	err := svc.UpdateSlug(context.Background(), "new-slug-name")

	require.NoError(t, err)
	assert.Equal(t, "new-slug-name", profile.Slug)
	assert.NotEqual(t, oldSlug, profile.Slug)
}

func TestUpdateSlug_SlugTaken(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.profileRepo.slugExists = true // slug is already taken

	err := svc.UpdateSlug(context.Background(), "taken-slug")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrSlugAlreadyTaken, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: SetTags
// ---------------------------------------------------------------------------

func TestSetTags_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.profileRepo.getErr = nil

	tagIds := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}

	err := svc.SetTags(context.Background(), tagIds)

	require.NoError(t, err)
	_ = deps // tag assign was called via ReplaceAll
}

func TestSetTags_ExceedsLimit(t *testing.T) {
	svc, _ := setupPortfolioTest()

	// Create 11 tags (limit is 10)
	tagIds := make([]uuid.UUID, 11)
	for i := range tagIds {
		tagIds[i] = uuid.New()
	}

	err := svc.SetTags(context.Background(), tagIds)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTagLimitReached, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: AddSocialLink
// ---------------------------------------------------------------------------

func TestAddSocialLink_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.socialLinkRepo.count = 0
	deps.socialLinkRepo.platformExists = false

	result, err := svc.AddSocialLink(context.Background(), "instagram", "https://instagram.com/johndoe")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "instagram", result.Platform)
}

func TestAddSocialLink_PlatformAlreadyLinked(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.socialLinkRepo.count = 1
	deps.socialLinkRepo.platformExists = true

	_, err := svc.AddSocialLink(context.Background(), "instagram", "https://instagram.com/other")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrPlatformAlreadyLinked, appErr.Code)
}

func TestAddSocialLink_LimitReached(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.socialLinkRepo.count = 6
	deps.socialLinkRepo.platformExists = false

	_, err := svc.AddSocialLink(context.Background(), "instagram", "https://instagram.com/johndoe")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrSocialLinkLimitReached, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: AddGalleryAsset
// ---------------------------------------------------------------------------

func TestAddGalleryAsset_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.galleryRepo.count = 0

	result, err := svc.AddGalleryAsset(context.Background(), "https://cdn.example.com/photo.jpg", "image", "My caption")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "https://cdn.example.com/photo.jpg", result.Url)
}

func TestAddGalleryAsset_LimitReached(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.galleryRepo.count = 10

	_, err := svc.AddGalleryAsset(context.Background(), "https://cdn.example.com/photo.jpg", "image", "Caption")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrGalleryLimitReached, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: AddTestimonial
// ---------------------------------------------------------------------------

func TestAddTestimonial_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.testimonialRepo.count = 0

	result, err := svc.AddTestimonial(context.Background(), "Jane Smith", "Great trainer!", "https://cdn.example.com/jane.jpg")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Jane Smith", result.ClientName)
}

func TestAddTestimonial_LimitReached(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.testimonialRepo.count = 5

	_, err := svc.AddTestimonial(context.Background(), "Jane Smith", "Great trainer!", "")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrTestimonialLimitReached, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: GetPublicProfile
// ---------------------------------------------------------------------------

func TestGetPublicProfile_Published(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.IsPublished = true
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	result, err := svc.GetPublicProfile(context.Background(), profile.Slug, "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "John Doe", result.TrainerName)
	assert.Equal(t, profile.Slug, result.Slug)
	assert.Equal(t, "https://cdn.example.com/pic.jpg", result.ProfileImageUrl)
	assert.Equal(t, "https://cdn.example.com/cover.jpg", result.CoverImageUrl)
}

func TestGetPublicProfile_NotPublished(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.IsPublished = false
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	_, err := svc.GetPublicProfile(context.Background(), profile.Slug, "en")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrProfileNotPublished, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: UpdateProfile
// ---------------------------------------------------------------------------

func TestUpdateProfile_SuccessPartialFields(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	newHeadline := "Updated headline"
	newBio := "Updated bio text"
	cmd := &interfaces.UpdateProfileCommand{
		Headline: &newHeadline,
		Bio:      &newBio,
	}

	result, err := svc.UpdateProfile(context.Background(), cmd, "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Updated headline", result.Headline)
	assert.Equal(t, "Updated bio text", result.Bio)
	// Original slug should remain unchanged
	assert.Equal(t, profile.Slug, result.Slug)
}

func TestUpdateProfile_AllFields(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	headline := "Full update"
	bio := "Full bio"
	phone := "+385911234567"
	city := "Zagreb"
	country := "HR"
	years := 5
	certs := []string{"ACE", "NASM"}
	langs := []string{"en", "hr"}
	website := "https://example.com"
	accepting := true
	price := 50
	monthlyPrice := 199
	currency := "EUR"
	duration := 60
	cmd := &interfaces.UpdateProfileCommand{
		Headline:               &headline,
		Bio:                    &bio,
		Phone:                  &phone,
		LocationCity:           &city,
		LocationCountry:        &country,
		YearsOfExperience:      &years,
		Certifications:         &certs,
		Languages:              &langs,
		WebsiteUrl:             &website,
		AcceptingClients:       &accepting,
		PricePerSession:        &price,
		PricePerMonth:          &monthlyPrice,
		PriceCurrency:          &currency,
		SessionDurationMinutes: &duration,
	}

	result, err := svc.UpdateProfile(context.Background(), cmd, "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Full update", result.Headline)
	assert.Equal(t, "Full bio", result.Bio)
	assert.Equal(t, "+385911234567", result.Phone)
	assert.Equal(t, "Zagreb", result.LocationCity)
	assert.Equal(t, "HR", result.LocationCountry)
	assert.Equal(t, 5, result.YearsOfExperience)
	assert.Equal(t, []string{"ACE", "NASM"}, result.Certifications)
	assert.Equal(t, []string{"en", "hr"}, result.Languages)
	assert.Equal(t, "https://example.com", result.WebsiteUrl)
	assert.True(t, result.AcceptingClients)
	assert.Equal(t, 50, result.PricePerSession)
	assert.Equal(t, 199, result.PricePerMonth)
	assert.Equal(t, "EUR", result.PriceCurrency)
	assert.Equal(t, 60, result.SessionDurationMinutes)
}

// ---------------------------------------------------------------------------
// Tests: GetAnalytics
// ---------------------------------------------------------------------------

func TestGetAnalytics_ReturnsViewCounts(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.viewRepo.totalViews = 42
	deps.viewRepo.dailyViews = []repositories.DailyViewCount{
		{Date: time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC), Count: 5},
		{Date: time.Date(2026, 4, 11, 0, 0, 0, 0, time.UTC), Count: 3},
	}

	result, err := svc.GetAnalytics(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(42), result.TotalViews)
	assert.Equal(t, int64(42), result.Views7Days)
	assert.Equal(t, int64(42), result.Views30Days)
	assert.Len(t, result.DailyViews, 2)
	assert.Equal(t, "2026-04-10", result.DailyViews[0].Date)
	assert.Equal(t, int64(5), result.DailyViews[0].Count)
}

// ---------------------------------------------------------------------------
// Tests: GetPreviewProfile
// ---------------------------------------------------------------------------

func TestGetPreviewProfile_ReturnsEvenWhenUnpublished(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.IsPublished = false
	profile.Bio = "Preview bio"
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	// Cache miss forces stats computation from repos
	deps.statsRepo.totalClients = 10
	deps.statsRepo.totalWorkouts = 100
	deps.statsRepo.activeRoutines = 3
	deps.viewRepo.totalViews = 50

	result, err := svc.GetPreviewProfile(context.Background(), "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "John Doe", result.TrainerName)
	assert.Equal(t, profile.Slug, result.Slug)
	assert.Equal(t, "Preview bio", result.Bio)
	assert.Equal(t, int64(10), result.Stats.TotalClientsTrained)
	assert.Equal(t, int64(100), result.Stats.TotalWorkoutsSupervised)
	assert.Equal(t, int64(3), result.Stats.ActiveRoutines)
	assert.Equal(t, int64(50), result.Stats.TotalViews)
}

// ---------------------------------------------------------------------------
// Tests: GetPublicProfileById
// ---------------------------------------------------------------------------

func TestGetPublicProfileById_ReturnsPublishedProfile(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.IsPublished = true
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.statsRepo.totalClients = 5

	result, err := svc.GetPublicProfileById(context.Background(), fixedTrainerId, "en")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, fixedTrainerId, result.TrainerId)
	assert.Equal(t, "John Doe", result.TrainerName)
}

func TestGetPublicProfileById_NotPublished(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.IsPublished = false
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	_, err := svc.GetPublicProfileById(context.Background(), fixedTrainerId, "en")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ErrProfileNotPublished, appErr.Code)
}

// ---------------------------------------------------------------------------
// Tests: RecordView
// ---------------------------------------------------------------------------

func TestRecordView_DoesNotError(t *testing.T) {
	svc, _ := setupPortfolioTest()

	// RecordView is fire-and-forget (goroutine), should not panic
	assert.NotPanics(t, func() {
		svc.RecordView(context.Background(), fixedTrainerId, "google", "cpc", "spring")
	})
	// Give the goroutine a moment to complete
	time.Sleep(50 * time.Millisecond)
}

// ---------------------------------------------------------------------------
// Tests: ResolveSlugRedirect
// ---------------------------------------------------------------------------

func TestResolveSlugRedirect_ReturnsCurrentSlug(t *testing.T) {
	svc, deps := setupPortfolioTest()
	// The old slug is NOT a current slug (GetBySlug returns error by default since profile.Slug won't match)
	// Set up slug history to return a trainer ID
	tid := fixedTrainerId
	deps.slugHistoryRepo.trainerId = &tid
	// Set up the profile so GetByTrainerId returns the current profile
	profile := newExistingProfile(fixedTrainerId)
	profile.Slug = "current-slug-ab12"
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	result, err := svc.ResolveSlugRedirect(context.Background(), "old-slug-xy99")

	require.NoError(t, err)
	assert.Equal(t, "current-slug-ab12", result)
}

func TestResolveSlugRedirect_CurrentSlugNoRedirect(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil

	// When the slug IS the current slug, it returns empty (no redirect needed)
	result, err := svc.ResolveSlugRedirect(context.Background(), profile.Slug)

	require.NoError(t, err)
	assert.Equal(t, "", result)
}

// ---------------------------------------------------------------------------
// Tests: GetAllTags
// ---------------------------------------------------------------------------

func TestGetAllTags_ReturnsLocalizedTags(t *testing.T) {
	svc, deps := setupPortfolioTest()
	tagId := uuid.New()
	deps.tagRepo.tags = []entities.TrainerTag{
		{
			Id:        tagId,
			Slug:      "weight-loss",
			NameEn:    "Weight Loss",
			NameHr:    "Gubitak tezine",
			Category:  "goal",
			Icon:      "scale",
			SortOrder: 1,
		},
	}

	// English
	resultEn, err := svc.GetAllTags(context.Background(), "en")
	require.NoError(t, err)
	require.Len(t, resultEn, 1)
	assert.Equal(t, "Weight Loss", resultEn[0].Name)
	assert.Equal(t, "weight-loss", resultEn[0].Slug)

	// Croatian
	resultHr, err := svc.GetAllTags(context.Background(), "hr")
	require.NoError(t, err)
	require.Len(t, resultHr, 1)
	assert.Equal(t, "Gubitak tezine", resultHr[0].Name)
}

// ---------------------------------------------------------------------------
// Tests: UpdateSocialLink
// ---------------------------------------------------------------------------

func TestUpdateSocialLink_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	linkId := uuid.New()
	deps.socialLinkRepo.byIdLink = &entities.TrainerSocialLink{
		Id:        linkId,
		TrainerId: fixedTrainerId,
		Platform:  "instagram",
		Url:       "https://instagram.com/old",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	result, err := svc.UpdateSocialLink(context.Background(), linkId, "https://instagram.com/new")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "https://instagram.com/new", result.Url)
	assert.Equal(t, "instagram", result.Platform)
}

// ---------------------------------------------------------------------------
// Tests: DeleteSocialLink
// ---------------------------------------------------------------------------

func TestDeleteSocialLink_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	linkId := uuid.New()
	deps.socialLinkRepo.byIdLink = &entities.TrainerSocialLink{
		Id:        linkId,
		TrainerId: fixedTrainerId,
		Platform:  "facebook",
		Url:       "https://facebook.com/johndoe",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	err := svc.DeleteSocialLink(context.Background(), linkId)

	require.NoError(t, err)
}

// ---------------------------------------------------------------------------
// Tests: GetSocialLinks
// ---------------------------------------------------------------------------

func TestGetSocialLinks_ReturnsLinksForTrainer(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.socialLinkRepo.links = []entities.TrainerSocialLink{
		{
			Id:        uuid.New(),
			TrainerId: fixedTrainerId,
			Platform:  "instagram",
			Url:       "https://instagram.com/johndoe",
		},
		{
			Id:        uuid.New(),
			TrainerId: fixedTrainerId,
			Platform:  "youtube",
			Url:       "https://youtube.com/@johndoe",
		},
	}

	result, err := svc.GetSocialLinks(context.Background())

	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, "instagram", result[0].Platform)
	assert.Equal(t, "youtube", result[1].Platform)
}

// ---------------------------------------------------------------------------
// Tests: DeleteGalleryAsset
// ---------------------------------------------------------------------------

func TestDeleteGalleryAsset_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	assetId := uuid.New()
	deps.galleryRepo.byIdAsset = &entities.TrainerGalleryAsset{
		Id:        assetId,
		TrainerId: fixedTrainerId,
		Url:       "https://cdn.example.com/photo.jpg",
		Type:      entities.GalleryAssetTypeImage,
		SortOrder: 0,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	err := svc.DeleteGalleryAsset(context.Background(), assetId)

	require.NoError(t, err)
}

// ---------------------------------------------------------------------------
// Tests: ReorderGallery
// ---------------------------------------------------------------------------

func TestReorderGallery_Success(t *testing.T) {
	svc, _ := setupPortfolioTest()

	orderedIds := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}

	err := svc.ReorderGallery(context.Background(), orderedIds)

	require.NoError(t, err)
}

func TestReorderGallery_EmptyIds_ReturnsValidationError(t *testing.T) {
	svc, _ := setupPortfolioTest()

	err := svc.ReorderGallery(context.Background(), []uuid.UUID{})

	require.Error(t, err)
}

// ---------------------------------------------------------------------------
// Tests: GetGalleryAssets
// ---------------------------------------------------------------------------

func TestGetGalleryAssets_ReturnsAssetsForTrainer(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.galleryRepo.assets = []entities.TrainerGalleryAsset{
		{
			Id:        uuid.New(),
			TrainerId: fixedTrainerId,
			Url:       "https://cdn.example.com/1.jpg",
			Type:      entities.GalleryAssetTypeImage,
			SortOrder: 0,
			Caption:   "First",
		},
		{
			Id:        uuid.New(),
			TrainerId: fixedTrainerId,
			Url:       "https://cdn.example.com/2.mp4",
			Type:      entities.GalleryAssetTypeVideo,
			SortOrder: 1,
			Caption:   "Second",
		},
	}

	result, err := svc.GetGalleryAssets(context.Background())

	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, "https://cdn.example.com/1.jpg", result[0].Url)
	assert.Equal(t, "image", result[0].Type)
	assert.Equal(t, "https://cdn.example.com/2.mp4", result[1].Url)
	assert.Equal(t, "video", result[1].Type)
}

// ---------------------------------------------------------------------------
// Tests: UpdateTestimonial
// ---------------------------------------------------------------------------

func TestUpdateTestimonial_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	testId := uuid.New()
	deps.testimonialRepo.byIdItem = &entities.TrainerTestimonial{
		Id:         testId,
		TrainerId:  fixedTrainerId,
		ClientName: "Old Name",
		Quote:      "Old quote",
		PhotoUrl:   "",
		SortOrder:  0,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	result, err := svc.UpdateTestimonial(context.Background(), testId, "New Name", "New quote", "https://cdn.example.com/photo.jpg")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "New Name", result.ClientName)
	assert.Equal(t, "New quote", result.Quote)
	assert.Equal(t, "https://cdn.example.com/photo.jpg", result.PhotoUrl)
}

// ---------------------------------------------------------------------------
// Tests: DeleteTestimonial
// ---------------------------------------------------------------------------

func TestDeleteTestimonial_Success(t *testing.T) {
	svc, deps := setupPortfolioTest()
	testId := uuid.New()
	deps.testimonialRepo.byIdItem = &entities.TrainerTestimonial{
		Id:         testId,
		TrainerId:  fixedTrainerId,
		ClientName: "Jane",
		Quote:      "Great trainer!",
		SortOrder:  0,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	err := svc.DeleteTestimonial(context.Background(), testId)

	require.NoError(t, err)
}

// ---------------------------------------------------------------------------
// Tests: GetTestimonials
// ---------------------------------------------------------------------------

func TestGetTestimonials_ReturnsTestimonialsForTrainer(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.testimonialRepo.testimonials = []entities.TrainerTestimonial{
		{
			Id:         uuid.New(),
			TrainerId:  fixedTrainerId,
			ClientName: "Alice",
			Quote:      "Amazing!",
			PhotoUrl:   "https://cdn.example.com/alice.jpg",
			SortOrder:  0,
		},
		{
			Id:         uuid.New(),
			TrainerId:  fixedTrainerId,
			ClientName: "Bob",
			Quote:      "Highly recommend!",
			PhotoUrl:   "",
			SortOrder:  1,
		},
	}

	result, err := svc.GetTestimonials(context.Background())

	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, "Alice", result[0].ClientName)
	assert.Equal(t, "Amazing!", result[0].Quote)
	assert.Equal(t, "Bob", result[1].ClientName)
}

func (n *stubPortfolioNotificationService) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *stubPortfolioNotificationService) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

type guardStub struct {
	err   error
	calls []uuid.UUID
}

func (g *guardStub) RequireConfirmed(_ context.Context, accountId uuid.UUID) error {
	g.calls = append(g.calls, accountId)
	return g.err
}

// #355: publishing a public portfolio needs a confirmed email; unpublishing doesn't.
func TestPublishProfile_RequiresConfirmedEmail(t *testing.T) {
	svc, deps := setupPortfolioTest()
	profile := newExistingProfile(fixedTrainerId)
	profile.Bio = "I have been training for 10 years."
	deps.profileRepo.profile = profile
	deps.profileRepo.getErr = nil
	deps.tagAssignRepo.count = 3
	guard := &guardStub{err: errFake}
	svc.WithEmailGuard(guard)

	require.ErrorIs(t, svc.PublishProfile(context.Background(), true), errFake)
	assert.False(t, profile.IsPublished)
	assert.Equal(t, []uuid.UUID{fixedTrainerId}, guard.calls)

	guard.err = nil
	require.NoError(t, svc.PublishProfile(context.Background(), true))
	assert.True(t, profile.IsPublished)

	guard.err = errFake
	require.NoError(t, svc.PublishProfile(context.Background(), false), "unpublish is always allowed")
	assert.Len(t, guard.calls, 2, "guard not consulted for unpublish")
}

// #387: input over a column limit must be a 400, never reach the database.
func TestUpdateProfile_RejectsInvalidFieldWithoutSaving(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.profileRepo.profile = newExistingProfile(fixedTrainerId)
	deps.profileRepo.getErr = nil

	phone := "+385 91 123 4567 ext. 1234"
	_, err := svc.UpdateProfile(context.Background(), &interfaces.UpdateProfileCommand{Phone: &phone}, "en")

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ValidationError, appErr.Type)
	assert.Equal(t, "phone_too_long", appErr.Message)
	assert.Equal(t, "phone", appErr.Fields["field"])
	assert.Zero(t, deps.profileRepo.updateCalls)
}

func TestUpdateProfile_NormalizesInput(t *testing.T) {
	svc, deps := setupPortfolioTest()
	deps.profileRepo.profile = newExistingProfile(fixedTrainerId)
	deps.profileRepo.getErr = nil

	bio := "  Trener snage  "
	country := "hr"
	currency := "eur"
	result, err := svc.UpdateProfile(context.Background(), &interfaces.UpdateProfileCommand{
		Bio:             &bio,
		LocationCountry: &country,
		PriceCurrency:   &currency,
	}, "en")

	require.NoError(t, err)
	assert.Equal(t, "Trener snage", result.Bio)
	assert.Equal(t, "HR", result.LocationCountry)
	assert.Equal(t, "EUR", result.PriceCurrency)
	assert.Equal(t, 1, deps.profileRepo.updateCalls)
}
