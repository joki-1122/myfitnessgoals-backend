package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type PortfolioService interface {
	// Trainer (authenticated)
	GetOrCreateProfile(ctx context.Context, lang string) (*dtos.TrainerProfileDto, error)
	UpdateProfile(ctx context.Context, cmd *UpdateProfileCommand, lang string) (*dtos.TrainerProfileDto, error)
	PublishProfile(ctx context.Context, publish bool) error
	UpdateSlug(ctx context.Context, newSlug string) error
	GetAnalytics(ctx context.Context) (*dtos.ProfileAnalyticsDto, error)

	// Preview (authenticated, ignores is_published)
	GetPreviewProfile(ctx context.Context, lang string) (*dtos.PublicTrainerProfileDto, error)

	// Public
	GetPublicProfile(ctx context.Context, slug, lang string) (*dtos.PublicTrainerProfileDto, error)
	GetPublicProfileById(ctx context.Context, trainerId uuid.UUID, lang string) (*dtos.PublicTrainerProfileDto, error)
	RecordView(ctx context.Context, trainerId uuid.UUID, utmSource, utmMedium, utmCampaign string)
	ResolveSlugRedirect(ctx context.Context, slug string) (string, error)

	// Tags (public)
	GetAllTags(ctx context.Context, lang string) ([]dtos.TrainerTagDto, error)

	// Tag assignments (trainer)
	SetTags(ctx context.Context, tagIds []uuid.UUID) error

	// Social links (trainer)
	AddSocialLink(ctx context.Context, platform, url string) (*dtos.TrainerSocialLinkDto, error)
	UpdateSocialLink(ctx context.Context, id uuid.UUID, url string) (*dtos.TrainerSocialLinkDto, error)
	DeleteSocialLink(ctx context.Context, id uuid.UUID) error
	GetSocialLinks(ctx context.Context) ([]dtos.TrainerSocialLinkDto, error)

	// Gallery (trainer)
	AddGalleryAsset(ctx context.Context, assetUrl, assetType, caption string) (*dtos.TrainerGalleryAssetDto, error)
	DeleteGalleryAsset(ctx context.Context, id uuid.UUID) error
	ReorderGallery(ctx context.Context, orderedIds []uuid.UUID) error
	GetGalleryAssets(ctx context.Context) ([]dtos.TrainerGalleryAssetDto, error)

	// Testimonials (trainer)
	AddTestimonial(ctx context.Context, clientName, quote, photoUrl string) (*dtos.TrainerTestimonialDto, error)
	UpdateTestimonial(ctx context.Context, id uuid.UUID, clientName, quote, photoUrl string) (*dtos.TrainerTestimonialDto, error)
	DeleteTestimonial(ctx context.Context, id uuid.UUID) error
	GetTestimonials(ctx context.Context) ([]dtos.TrainerTestimonialDto, error)
}

// UpdateProfileCommand has the fields for profile update.
// Only non-nil fields are applied.
type UpdateProfileCommand struct {
	Headline               *string   `json:"headline"`
	Bio                    *string   `json:"bio"`
	Phone                  *string   `json:"phone"`
	LocationCity           *string   `json:"location_city"`
	LocationCountry        *string   `json:"location_country"`
	YearsOfExperience      *int      `json:"years_of_experience"`
	Certifications         *[]string `json:"certifications"`
	Languages              *[]string `json:"languages"`
	WebsiteUrl             *string   `json:"website_url"`
	AcceptingClients       *bool     `json:"accepting_clients"`
	PricePerSession        *int      `json:"price_per_session"`
	PricePerMonth          *int      `json:"price_per_month"`
	PriceCurrency          *string   `json:"price_currency"`
	SessionDurationMinutes *int      `json:"session_duration_minutes"`
}

type AdminTagService interface {
	GetAllTags(ctx context.Context) ([]dtos.AdminTrainerTagDto, error)
	CreateTag(ctx context.Context, slug, nameEn, nameHr, category, icon string, sortOrder int) (*dtos.AdminTrainerTagDto, error)
	UpdateTag(ctx context.Context, id uuid.UUID, slug, nameEn, nameHr, category, icon string, sortOrder int) (*dtos.AdminTrainerTagDto, error)
	DeleteTag(ctx context.Context, id uuid.UUID) error
}
