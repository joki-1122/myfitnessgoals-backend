package entities

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type TrainerProfile struct {
	Id                     uuid.UUID
	TrainerId              uuid.UUID
	Slug                   string
	Headline               string
	Bio                    string
	Phone                  string
	LocationCity           string
	LocationCountry        string
	YearsOfExperience      int
	Certifications         pq.StringArray
	Languages              pq.StringArray
	WebsiteUrl             string
	AcceptingClients       bool
	PricePerSession        int
	PricePerMonth          int
	PriceCurrency          string
	SessionDurationMinutes int
	IsPublished            bool
	IsFeatured             bool
	IsVerified             bool
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeletedAt              *time.Time
}

func NewTrainerProfile(trainerId uuid.UUID, firstName, lastName string) *TrainerProfile {
	slug := generateSlug(firstName, lastName)
	return &TrainerProfile{
		Id:                     uuid.New(),
		TrainerId:              trainerId,
		Slug:                   slug,
		Headline:               "",
		Bio:                    "",
		Phone:                  "",
		LocationCity:           "",
		LocationCountry:        "",
		YearsOfExperience:      0,
		Certifications:         pq.StringArray{},
		Languages:              pq.StringArray{},
		WebsiteUrl:             "",
		AcceptingClients:       true,
		PricePerSession:        0,
		PricePerMonth:          0,
		PriceCurrency:          "EUR",
		SessionDurationMinutes: 0,
		IsPublished:            false,
		IsFeatured:             false,
		IsVerified:             false,
		CreatedAt:              time.Now().UTC(),
		UpdatedAt:              time.Now().UTC(),
	}
}

var slugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`)

func (p *TrainerProfile) ValidateSlug(slug string) error {
	if len(slug) < 3 || len(slug) > 50 {
		return errors.NewValidationError(errors.ErrRequiredField, "slug_invalid_length", map[string]interface{}{"field": "slug", "min": 3, "max": 50})
	}
	if !slugRegex.MatchString(slug) {
		return errors.NewValidationError(errors.ErrRequiredField, "slug_invalid_format", map[string]interface{}{"field": "slug"})
	}
	return nil
}

// ValidateForPublish checks the minimum a public profile needs. The message is
// one translated summary of every requirement, so the trainer learns everything
// they have to add at once; Fields lists exactly which ones are missing (#387).
func (p *TrainerProfile) ValidateForPublish(hasProfileImage bool, tagCount int) error {
	fields := make(map[string]interface{})

	if strings.TrimSpace(p.Bio) == "" {
		fields["bio"] = "bio_required"
	}
	if !hasProfileImage {
		fields["profile_image"] = "profile_image_required"
	}
	if tagCount == 0 {
		fields["tags"] = "tags_required"
	}
	if len(fields) > 0 {
		return errors.NewValidationError(errors.ErrRequiredField, "portfolio_publish_requirements", fields)
	}
	return nil
}

// Field limits for the editable portfolio fields. String limits are in
// characters (runes), not bytes, so "č" or "ž" count once (#387). The column
// limits in trainer_profiles must stay at or above these.
const (
	ProfileHeadlineMax      = 150
	ProfileBioMax           = 1000
	ProfilePhoneMax         = 20
	ProfileCityMax          = 100
	ProfileWebsiteMax       = 500
	ProfileYearsMax         = 80
	ProfilePriceMaxCents    = 10_000_000 // 100,000.00 in the profile currency
	ProfileDurationMin      = 5
	ProfileDurationMax      = 480
	ProfileListMaxItems     = 20
	ProfileListItemMaxChars = 100
)

var (
	countryCodeRegex  = regexp.MustCompile(`^[A-Z]{2}$`)
	currencyCodeRegex = regexp.MustCompile(`^[A-Z]{3}$`)
)

// NormalizeForUpdate trims user input and upper-cases the ISO codes so the
// same value is stored whatever the client sent.
func (p *TrainerProfile) NormalizeForUpdate() {
	p.Headline = strings.TrimSpace(p.Headline)
	p.Bio = strings.TrimSpace(p.Bio)
	p.Phone = strings.TrimSpace(p.Phone)
	p.LocationCity = strings.TrimSpace(p.LocationCity)
	p.LocationCountry = strings.ToUpper(strings.TrimSpace(p.LocationCountry))
	p.WebsiteUrl = strings.TrimSpace(p.WebsiteUrl)
	p.PriceCurrency = strings.ToUpper(strings.TrimSpace(p.PriceCurrency))
	if p.PriceCurrency == "" {
		p.PriceCurrency = "EUR"
	}
	p.Certifications = normalizeList(p.Certifications)
	p.Languages = normalizeList(p.Languages)
}

// normalizeList trims items and drops empty and case-insensitive duplicates.
func normalizeList(items pq.StringArray) pq.StringArray {
	out := pq.StringArray{}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		key := strings.ToLower(item)
		if item == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}

// ValidateForUpdate checks every editable field against its limits so bad
// input is a 400 with a translated message, never a database error (#387).
func (p *TrainerProfile) ValidateForUpdate() error {
	if err := p.ValidateHeadline(); err != nil {
		return err
	}
	if err := p.ValidateBio(); err != nil {
		return err
	}
	if utf8.RuneCountInString(p.Phone) > ProfilePhoneMax {
		return errors.NewValidationError(errors.ErrRequiredField, "phone_too_long", map[string]interface{}{"field": "phone", "max": ProfilePhoneMax})
	}
	if utf8.RuneCountInString(p.LocationCity) > ProfileCityMax {
		return errors.NewValidationError(errors.ErrRequiredField, "city_too_long", map[string]interface{}{"field": "location_city", "max": ProfileCityMax})
	}
	if p.LocationCountry != "" && !countryCodeRegex.MatchString(p.LocationCountry) {
		return errors.NewValidationError(errors.ErrRequiredField, "country_code_invalid", map[string]interface{}{"field": "location_country"})
	}
	if err := validateWebsite(p.WebsiteUrl); err != nil {
		return err
	}
	if p.YearsOfExperience < 0 || p.YearsOfExperience > ProfileYearsMax {
		return errors.NewValidationError(errors.ErrRequiredField, "years_of_experience_invalid", map[string]interface{}{"field": "years_of_experience", "min": 0, "max": ProfileYearsMax})
	}
	if p.PricePerSession < 0 || p.PricePerSession > ProfilePriceMaxCents {
		return errors.NewValidationError(errors.ErrRequiredField, "price_invalid", map[string]interface{}{"field": "price_per_session", "min": 0, "max": ProfilePriceMaxCents})
	}
	if p.PricePerMonth < 0 || p.PricePerMonth > ProfilePriceMaxCents {
		return errors.NewValidationError(errors.ErrRequiredField, "price_invalid", map[string]interface{}{"field": "price_per_month", "min": 0, "max": ProfilePriceMaxCents})
	}
	if !currencyCodeRegex.MatchString(p.PriceCurrency) {
		return errors.NewValidationError(errors.ErrRequiredField, "currency_code_invalid", map[string]interface{}{"field": "price_currency"})
	}
	// 0 means "not set" (the default for new profiles).
	if p.SessionDurationMinutes != 0 && (p.SessionDurationMinutes < ProfileDurationMin || p.SessionDurationMinutes > ProfileDurationMax) {
		return errors.NewValidationError(errors.ErrRequiredField, "session_duration_invalid", map[string]interface{}{"field": "session_duration_minutes", "min": ProfileDurationMin, "max": ProfileDurationMax})
	}
	if err := validateList("certifications", "certifications_invalid", p.Certifications); err != nil {
		return err
	}
	return validateList("languages", "languages_invalid", p.Languages)
}

// validateWebsite accepts an empty value or an absolute http(s) URL. Other
// schemes (javascript:, data:) would turn the public link into a script.
func validateWebsite(raw string) error {
	if raw == "" {
		return nil
	}
	invalid := errors.NewValidationError(errors.ErrRequiredField, "website_url_invalid", map[string]interface{}{"field": "website_url", "max": ProfileWebsiteMax})
	if utf8.RuneCountInString(raw) > ProfileWebsiteMax {
		return invalid
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return invalid
	}
	return nil
}

func validateList(field, key string, items pq.StringArray) error {
	if len(items) > ProfileListMaxItems {
		return errors.NewValidationError(errors.ErrRequiredField, key, map[string]interface{}{"field": field, "max_items": ProfileListMaxItems, "max": ProfileListItemMaxChars})
	}
	for _, item := range items {
		if utf8.RuneCountInString(item) > ProfileListItemMaxChars {
			return errors.NewValidationError(errors.ErrRequiredField, key, map[string]interface{}{"field": field, "max_items": ProfileListMaxItems, "max": ProfileListItemMaxChars})
		}
	}
	return nil
}

func (p *TrainerProfile) ValidateBio() error {
	if utf8.RuneCountInString(p.Bio) > ProfileBioMax {
		return errors.NewValidationError(errors.ErrRequiredField, "bio_too_long", map[string]interface{}{"field": "bio", "max": ProfileBioMax})
	}
	return nil
}

func (p *TrainerProfile) ValidateHeadline() error {
	if utf8.RuneCountInString(p.Headline) > ProfileHeadlineMax {
		return errors.NewValidationError(errors.ErrRequiredField, "headline_too_long", map[string]interface{}{"field": "headline", "max": ProfileHeadlineMax})
	}
	return nil
}

// CompletionScore returns a 0-100 percentage of profile completeness.
func (p *TrainerProfile) CompletionScore(hasProfileImage bool, tagCount, socialLinkCount, galleryCount, testimonialCount int) int {
	score := 0
	// Bio: 20 points
	if p.Bio != "" {
		score += 20
	}
	// Headline: 10 points
	if p.Headline != "" {
		score += 10
	}
	// Profile image: 20 points
	if hasProfileImage {
		score += 20
	}
	// Tags: 15 points (at least 1)
	if tagCount > 0 {
		score += 15
	}
	// Social links: 10 points (at least 1)
	if socialLinkCount > 0 {
		score += 10
	}
	// Gallery: 15 points (at least 1)
	if galleryCount > 0 {
		score += 15
	}
	// Testimonials: 10 points (at least 1)
	if testimonialCount > 0 {
		score += 10
	}
	return score
}

func (p *TrainerProfile) IsDeleted() bool {
	return p.DeletedAt != nil
}

func generateSlug(firstName, lastName string) string {
	base := strings.ToLower(strings.TrimSpace(firstName) + "-" + strings.TrimSpace(lastName))
	// Remove non-alphanumeric chars except hyphens
	reg := regexp.MustCompile(`[^a-z0-9-]`)
	base = reg.ReplaceAllString(base, "")
	// Collapse multiple hyphens
	reg = regexp.MustCompile(`-+`)
	base = reg.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "trainer"
	}
	suffix := make([]byte, 2)
	_, _ = rand.Read(suffix)
	return fmt.Sprintf("%s-%s", base, hex.EncodeToString(suffix))
}
