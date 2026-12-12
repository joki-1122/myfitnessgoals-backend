package entities

import (
	stderrors "errors"
	"strings"
	"testing"

	apperrors "myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func validProfile() *TrainerProfile {
	p := NewTrainerProfile(uuid.New(), "Ana", "Horvat")
	p.Bio = "Strength coach"
	p.SessionDurationMinutes = 60
	return p
}

// appErrMessage returns the translation key of an AppError, or "" for nil.
func appErrMessage(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var appErr *apperrors.AppError
	if !stderrors.As(err, &appErr) {
		t.Fatalf("expected *AppError, got %T: %v", err, err)
	}
	return appErr.Message
}

func TestValidateForUpdate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(p *TrainerProfile)
		wantKey string
	}{
		{"valid profile", func(p *TrainerProfile) {}, ""},
		// #387: limits count characters, not bytes, so Croatian letters fit.
		{"bio of 1000 Croatian letters", func(p *TrainerProfile) { p.Bio = strings.Repeat("č", 1000) }, ""},
		{"bio of 1001 characters", func(p *TrainerProfile) { p.Bio = strings.Repeat("a", 1001) }, "bio_too_long"},
		{"headline of 150 Croatian letters", func(p *TrainerProfile) { p.Headline = strings.Repeat("ž", 150) }, ""},
		{"headline of 151 characters", func(p *TrainerProfile) { p.Headline = strings.Repeat("a", 151) }, "headline_too_long"},
		{"phone of 20 characters", func(p *TrainerProfile) { p.Phone = "+385 91 123 4567 890" }, ""},
		{"phone of 21 characters", func(p *TrainerProfile) { p.Phone = "+385 91 123 4567 8901" }, "phone_too_long"},
		{"city of 101 characters", func(p *TrainerProfile) { p.LocationCity = strings.Repeat("a", 101) }, "city_too_long"},
		{"empty country", func(p *TrainerProfile) { p.LocationCountry = "" }, ""},
		{"numeric country", func(p *TrainerProfile) { p.LocationCountry = "12" }, "country_code_invalid"},
		{"three-letter country", func(p *TrainerProfile) { p.LocationCountry = "HRV" }, "country_code_invalid"},
		{"https website", func(p *TrainerProfile) { p.WebsiteUrl = "https://coach.hr/about" }, ""},
		{"javascript website", func(p *TrainerProfile) { p.WebsiteUrl = "javascript:alert(1)" }, "website_url_invalid"},
		{"website without scheme", func(p *TrainerProfile) { p.WebsiteUrl = "coach.hr" }, "website_url_invalid"},
		{"website without host", func(p *TrainerProfile) { p.WebsiteUrl = "https://" }, "website_url_invalid"},
		{"website over 500 characters", func(p *TrainerProfile) { p.WebsiteUrl = "https://a.hr/" + strings.Repeat("a", 500) }, "website_url_invalid"},
		{"negative years", func(p *TrainerProfile) { p.YearsOfExperience = -1 }, "years_of_experience_invalid"},
		{"81 years", func(p *TrainerProfile) { p.YearsOfExperience = 81 }, "years_of_experience_invalid"},
		{"negative session price", func(p *TrainerProfile) { p.PricePerSession = -1 }, "price_invalid"},
		{"monthly price over max", func(p *TrainerProfile) { p.PricePerMonth = ProfilePriceMaxCents + 1 }, "price_invalid"},
		{"four-letter currency", func(p *TrainerProfile) { p.PriceCurrency = "EURO" }, "currency_code_invalid"},
		{"unset session duration", func(p *TrainerProfile) { p.SessionDurationMinutes = 0 }, ""},
		{"negative session duration", func(p *TrainerProfile) { p.SessionDurationMinutes = -10 }, "session_duration_invalid"},
		{"session duration over 8 hours", func(p *TrainerProfile) { p.SessionDurationMinutes = 481 }, "session_duration_invalid"},
		{"21 certifications", func(p *TrainerProfile) {
			p.Certifications = make(pq.StringArray, 21)
			for i := range p.Certifications {
				p.Certifications[i] = "cert"
			}
		}, "certifications_invalid"},
		{"language over 100 characters", func(p *TrainerProfile) { p.Languages = pq.StringArray{strings.Repeat("a", 101)} }, "languages_invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validProfile()
			tt.mutate(p)
			if got := appErrMessage(t, p.ValidateForUpdate()); got != tt.wantKey {
				t.Errorf("ValidateForUpdate() key = %q, want %q", got, tt.wantKey)
			}
		})
	}
}

func TestNormalizeForUpdate(t *testing.T) {
	p := validProfile()
	p.Headline = "  Coach  "
	p.Bio = "\n Bio \t"
	p.Phone = " 091 "
	p.LocationCity = " Split "
	p.LocationCountry = " hr "
	p.WebsiteUrl = " https://coach.hr "
	p.PriceCurrency = " eur "
	p.Certifications = pq.StringArray{" NASM ", "", "nasm", "ACE"}
	p.Languages = pq.StringArray{"  "}

	p.NormalizeForUpdate()

	checks := map[string][2]string{
		"headline": {p.Headline, "Coach"},
		"bio":      {p.Bio, "Bio"},
		"phone":    {p.Phone, "091"},
		"city":     {p.LocationCity, "Split"},
		"country":  {p.LocationCountry, "HR"},
		"website":  {p.WebsiteUrl, "https://coach.hr"},
		"currency": {p.PriceCurrency, "EUR"},
	}
	for field, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", field, c[0], c[1])
		}
	}
	if strings.Join(p.Certifications, ",") != "NASM,ACE" {
		t.Errorf("certifications = %v, want [NASM ACE]", p.Certifications)
	}
	if len(p.Languages) != 0 {
		t.Errorf("languages = %v, want empty", p.Languages)
	}
}

func TestNormalizeForUpdateDefaultsEmptyCurrency(t *testing.T) {
	p := validProfile()
	p.PriceCurrency = "  "
	p.NormalizeForUpdate()
	if p.PriceCurrency != "EUR" {
		t.Errorf("currency = %q, want EUR", p.PriceCurrency)
	}
}

func TestValidateForPublish(t *testing.T) {
	tests := []struct {
		name       string
		bio        string
		hasImage   bool
		tags       int
		wantFields []string
	}{
		{"complete profile", "Coach", true, 1, nil},
		{"whitespace-only bio counts as missing", "   ", true, 1, []string{"bio"}},
		{"everything missing", "", false, 0, []string{"bio", "profile_image", "tags"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validProfile()
			p.Bio = tt.bio
			err := p.ValidateForPublish(tt.hasImage, tt.tags)
			if tt.wantFields == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			var appErr *apperrors.AppError
			if !stderrors.As(err, &appErr) {
				t.Fatalf("expected *AppError, got %v", err)
			}
			if appErr.Message != "portfolio_publish_requirements" {
				t.Errorf("message = %q, want portfolio_publish_requirements", appErr.Message)
			}
			if len(appErr.Fields) != len(tt.wantFields) {
				t.Errorf("fields = %v, want keys %v", appErr.Fields, tt.wantFields)
			}
			for _, f := range tt.wantFields {
				if _, ok := appErr.Fields[f]; !ok {
					t.Errorf("missing field %q in %v", f, appErr.Fields)
				}
			}
		})
	}
}
