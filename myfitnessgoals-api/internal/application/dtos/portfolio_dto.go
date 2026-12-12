package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type TrainerProfileDto struct {
	Id                     uuid.UUID       `json:"id"`
	TrainerId              uuid.UUID       `json:"trainer_id"`
	CoverImageUrl          string          `json:"cover_image_url"`
	Slug                   string          `json:"slug"`
	Headline               string          `json:"headline"`
	Bio                    string          `json:"bio"`
	Phone                  string          `json:"phone"`
	LocationCity           string          `json:"location_city"`
	LocationCountry        string          `json:"location_country"`
	YearsOfExperience      int             `json:"years_of_experience"`
	Certifications         []string        `json:"certifications"`
	Languages              []string        `json:"languages"`
	WebsiteUrl             string          `json:"website_url"`
	AcceptingClients       bool            `json:"accepting_clients"`
	PricePerSession        int             `json:"price_per_session"`
	PricePerMonth          int             `json:"price_per_month"`
	PriceCurrency          string          `json:"price_currency"`
	SessionDurationMinutes int             `json:"session_duration_minutes"`
	IsPublished            bool            `json:"is_published"`
	IsFeatured             bool            `json:"is_featured"`
	IsVerified             bool            `json:"is_verified"`
	IsDeleted              bool            `json:"is_deleted"`
	CompletionScore        int             `json:"completion_score"`
	Tags                   []TrainerTagDto `json:"tags"`
	// HasProfileImage is set only on the trainer's own portfolio responses so the
	// editor can show what is still missing before publishing (#387).
	HasProfileImage *bool     `json:"has_profile_image,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PublicTrainerProfileDto struct {
	TrainerId              uuid.UUID                `json:"trainer_id"`
	TrainerName            string                   `json:"trainer_name"`
	ProfileImageUrl        string                   `json:"profile_image_url"`
	CoverImageUrl          string                   `json:"cover_image_url"`
	Slug                   string                   `json:"slug"`
	Headline               string                   `json:"headline"`
	Bio                    string                   `json:"bio"`
	Phone                  string                   `json:"phone"`
	LocationCity           string                   `json:"location_city"`
	LocationCountry        string                   `json:"location_country"`
	YearsOfExperience      int                      `json:"years_of_experience"`
	Certifications         []string                 `json:"certifications"`
	Languages              []string                 `json:"languages"`
	WebsiteUrl             string                   `json:"website_url"`
	AcceptingClients       bool                     `json:"accepting_clients"`
	PricePerSession        int                      `json:"price_per_session"`
	PricePerMonth          int                      `json:"price_per_month"`
	PriceCurrency          string                   `json:"price_currency"`
	SessionDurationMinutes int                      `json:"session_duration_minutes"`
	IsVerified             bool                     `json:"is_verified"`
	MemberSince            time.Time                `json:"member_since"`
	Tags                   []TrainerTagDto          `json:"tags"`
	SocialLinks            []TrainerSocialLinkDto   `json:"social_links"`
	Gallery                []TrainerGalleryAssetDto `json:"gallery"`
	Testimonials           []TrainerTestimonialDto  `json:"testimonials"`
	Stats                  PortfolioStatsDto        `json:"stats"`
}

// PortfolioPreviewDto is the compact portfolio teaser embedded in each item of
// the trainers browse list. It carries just enough to render a card and link to
// the public portfolio page (slug). It is only populated for trainers with a
// published profile; otherwise the field is omitted from the trainer response.
type PortfolioPreviewDto struct {
	Slug              string          `json:"slug"`
	IsPublished       bool            `json:"is_published"`
	Headline          string          `json:"headline"`
	LocationCity      string          `json:"location_city"`
	LocationCountry   string          `json:"location_country"`
	YearsOfExperience int             `json:"years_of_experience"`
	AcceptingClients  bool            `json:"accepting_clients"`
	IsVerified        bool            `json:"is_verified"`
	IsFeatured        bool            `json:"is_featured"`
	PricePerSession   int             `json:"price_per_session"`
	PricePerMonth     int             `json:"price_per_month"`
	PriceCurrency     string          `json:"price_currency"`
	Tags              []TrainerTagDto `json:"tags"`
}

func ToPortfolioPreviewDto(profile *entities.TrainerProfile, tags []entities.TrainerTag, lang string) *PortfolioPreviewDto {
	return &PortfolioPreviewDto{
		Slug:              profile.Slug,
		IsPublished:       profile.IsPublished,
		Headline:          profile.Headline,
		LocationCity:      profile.LocationCity,
		LocationCountry:   profile.LocationCountry,
		YearsOfExperience: profile.YearsOfExperience,
		AcceptingClients:  profile.AcceptingClients,
		IsVerified:        profile.IsVerified,
		IsFeatured:        profile.IsFeatured,
		PricePerSession:   profile.PricePerSession,
		PricePerMonth:     profile.PricePerMonth,
		PriceCurrency:     profile.PriceCurrency,
		Tags:              ToTrainerTagDtos(tags, lang),
	}
}

type TrainerTagDto struct {
	Id        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Icon      string    `json:"icon"`
	SortOrder int       `json:"sort_order"`
}

type AdminTrainerTagDto struct {
	Id        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	NameEn    string    `json:"name_en"`
	NameHr    string    `json:"name_hr"`
	Category  string    `json:"category"`
	Icon      string    `json:"icon"`
	SortOrder int       `json:"sort_order"`
}

type TrainerSocialLinkDto struct {
	Id       uuid.UUID `json:"id"`
	Platform string    `json:"platform"`
	Url      string    `json:"url"`
}

type TrainerGalleryAssetDto struct {
	Id        uuid.UUID `json:"id"`
	Url       string    `json:"url"`
	Type      string    `json:"type"`
	SortOrder int       `json:"sort_order"`
	Caption   string    `json:"caption"`
}

type TrainerTestimonialDto struct {
	Id         uuid.UUID `json:"id"`
	ClientName string    `json:"client_name"`
	Quote      string    `json:"quote"`
	PhotoUrl   string    `json:"photo_url"`
	SortOrder  int       `json:"sort_order"`
}

type PortfolioStatsDto struct {
	TotalClientsTrained     int64 `json:"total_clients_trained"`
	TotalWorkoutsSupervised int64 `json:"total_workouts_supervised"`
	ActiveRoutines          int64 `json:"active_routines"`
	TotalViews              int64 `json:"total_views"`
}

type ProfileAnalyticsDto struct {
	TotalViews  int64          `json:"total_views"`
	Views7Days  int64          `json:"views_7_days"`
	Views30Days int64          `json:"views_30_days"`
	DailyViews  []DailyViewDto `json:"daily_views"`
}

type DailyViewDto struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// --- Mapper functions ---

func ToTrainerProfileDto(entity *entities.TrainerProfile, completionScore int, tags []TrainerTagDto, coverImageUrl string) *TrainerProfileDto {
	if tags == nil {
		tags = []TrainerTagDto{}
	}
	return &TrainerProfileDto{
		Id:                     entity.Id,
		TrainerId:              entity.TrainerId,
		CoverImageUrl:          coverImageUrl,
		Slug:                   entity.Slug,
		Headline:               entity.Headline,
		Bio:                    entity.Bio,
		Phone:                  entity.Phone,
		LocationCity:           entity.LocationCity,
		LocationCountry:        entity.LocationCountry,
		YearsOfExperience:      entity.YearsOfExperience,
		Certifications:         stringArrayToSlice(entity.Certifications),
		Languages:              stringArrayToSlice(entity.Languages),
		WebsiteUrl:             entity.WebsiteUrl,
		AcceptingClients:       entity.AcceptingClients,
		PricePerSession:        entity.PricePerSession,
		PricePerMonth:          entity.PricePerMonth,
		PriceCurrency:          entity.PriceCurrency,
		SessionDurationMinutes: entity.SessionDurationMinutes,
		IsPublished:            entity.IsPublished,
		IsFeatured:             entity.IsFeatured,
		IsVerified:             entity.IsVerified,
		IsDeleted:              entity.IsDeleted(),
		CompletionScore:        completionScore,
		Tags:                   tags,
		CreatedAt:              entity.CreatedAt,
		UpdatedAt:              entity.UpdatedAt,
	}
}

func ToTrainerProfileDTOs(profiles []entities.TrainerProfile, tagsByTrainer map[uuid.UUID][]TrainerTagDto, coverImageByTrainer map[uuid.UUID]string) []TrainerProfileDto {
	result := make([]TrainerProfileDto, 0, len(profiles))
	for i := range profiles {
		tags := tagsByTrainer[profiles[i].TrainerId]
		result = append(result, *ToTrainerProfileDto(&profiles[i], 0, tags, coverImageByTrainer[profiles[i].TrainerId]))
	}
	return result
}

func ToTrainerTagDto(entity *entities.TrainerTag, lang string) *TrainerTagDto {
	name := entity.NameEn
	if lang == "hr" {
		name = entity.NameHr
	}
	return &TrainerTagDto{
		Id:        entity.Id,
		Slug:      entity.Slug,
		Name:      name,
		Category:  entity.Category,
		Icon:      entity.Icon,
		SortOrder: entity.SortOrder,
	}
}

func ToTrainerTagDtos(tags []entities.TrainerTag, lang string) []TrainerTagDto {
	dtos := make([]TrainerTagDto, 0, len(tags))
	for i := range tags {
		dtos = append(dtos, *ToTrainerTagDto(&tags[i], lang))
	}
	return dtos
}

func ToAdminTrainerTagDto(entity *entities.TrainerTag) *AdminTrainerTagDto {
	return &AdminTrainerTagDto{
		Id:        entity.Id,
		Slug:      entity.Slug,
		NameEn:    entity.NameEn,
		NameHr:    entity.NameHr,
		Category:  entity.Category,
		Icon:      entity.Icon,
		SortOrder: entity.SortOrder,
	}
}

func ToAdminTrainerTagDtos(tags []entities.TrainerTag) []AdminTrainerTagDto {
	dtos := make([]AdminTrainerTagDto, 0, len(tags))
	for i := range tags {
		dtos = append(dtos, *ToAdminTrainerTagDto(&tags[i]))
	}
	return dtos
}

func ToTrainerSocialLinkDto(entity *entities.TrainerSocialLink) *TrainerSocialLinkDto {
	return &TrainerSocialLinkDto{
		Id:       entity.Id,
		Platform: entity.Platform,
		Url:      entity.Url,
	}
}

func ToTrainerSocialLinkDtos(links []entities.TrainerSocialLink) []TrainerSocialLinkDto {
	dtos := make([]TrainerSocialLinkDto, 0, len(links))
	for i := range links {
		dtos = append(dtos, *ToTrainerSocialLinkDto(&links[i]))
	}
	return dtos
}

func ToTrainerGalleryAssetDto(entity *entities.TrainerGalleryAsset) *TrainerGalleryAssetDto {
	return &TrainerGalleryAssetDto{
		Id:        entity.Id,
		Url:       entity.Url,
		Type:      string(entity.Type),
		SortOrder: entity.SortOrder,
		Caption:   entity.Caption,
	}
}

func ToTrainerGalleryAssetDtos(assets []entities.TrainerGalleryAsset) []TrainerGalleryAssetDto {
	dtos := make([]TrainerGalleryAssetDto, 0, len(assets))
	for i := range assets {
		dtos = append(dtos, *ToTrainerGalleryAssetDto(&assets[i]))
	}
	return dtos
}

func ToTrainerTestimonialDto(entity *entities.TrainerTestimonial) *TrainerTestimonialDto {
	return &TrainerTestimonialDto{
		Id:         entity.Id,
		ClientName: entity.ClientName,
		Quote:      entity.Quote,
		PhotoUrl:   entity.PhotoUrl,
		SortOrder:  entity.SortOrder,
	}
}

func ToTrainerTestimonialDtos(testimonials []entities.TrainerTestimonial) []TrainerTestimonialDto {
	dtos := make([]TrainerTestimonialDto, 0, len(testimonials))
	for i := range testimonials {
		dtos = append(dtos, *ToTrainerTestimonialDto(&testimonials[i]))
	}
	return dtos
}

// stringArrayToSlice converts pq.StringArray (which may be nil) to a non-nil string slice for JSON serialization.
func stringArrayToSlice(arr []string) []string {
	if arr == nil {
		return []string{}
	}
	return arr
}
