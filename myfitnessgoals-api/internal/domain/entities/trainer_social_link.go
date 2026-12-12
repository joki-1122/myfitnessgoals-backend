package entities

import (
	"net/url"
	"strings"
	"time"

	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type TrainerSocialLink struct {
	Id        uuid.UUID
	TrainerId uuid.UUID
	Platform  string
	Url       string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

var validPlatforms = map[string]bool{
	"instagram": true,
	"facebook":  true,
	"youtube":   true,
	"tiktok":    true,
	"linkedin":  true,
	"twitter":   true,
}

// platformDomains maps each platform to its allowed registrable domains.
// x.com is Twitter's current domain; youtu.be is YouTube's short-link domain.
var platformDomains = map[string][]string{
	"instagram": {"instagram.com"},
	"facebook":  {"facebook.com", "fb.com"},
	"youtube":   {"youtube.com", "youtu.be"},
	"tiktok":    {"tiktok.com"},
	"linkedin":  {"linkedin.com"},
	"twitter":   {"twitter.com", "x.com"},
}

func validateUrlFormat(rawUrl string) string {
	if rawUrl == "" || len(rawUrl) > 500 {
		return "url_invalid"
	}
	parsed, err := url.ParseRequestURI(rawUrl)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return "url_invalid_format"
	}
	return ""
}

func urlMatchesPlatform(platform, rawUrl string) bool {
	parsed, _ := url.ParseRequestURI(rawUrl)
	host := strings.ToLower(parsed.Hostname())
	host = strings.TrimPrefix(host, "www.")
	for _, domain := range platformDomains[platform] {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func NewTrainerSocialLink(trainerId uuid.UUID, platform, rawUrl string) (*TrainerSocialLink, error) {
	fields := make(map[string]interface{})
	var firstError string

	platformValid := validPlatforms[platform]
	if !platformValid {
		fields["platform"] = "platform_invalid"
		if firstError == "" {
			firstError = "platform_invalid"
		}
	}

	if errKey := validateUrlFormat(rawUrl); errKey != "" {
		fields["url"] = errKey
		if firstError == "" {
			firstError = errKey
		}
	} else if platformValid && !urlMatchesPlatform(platform, rawUrl) {
		fields["url"] = "url_platform_mismatch"
		if firstError == "" {
			firstError = "url_platform_mismatch"
		}
	}

	if len(fields) > 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, firstError, fields)
	}

	return &TrainerSocialLink{
		Id:        uuid.New(),
		TrainerId: trainerId,
		Platform:  platform,
		Url:       rawUrl,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (l *TrainerSocialLink) UpdateUrl(rawUrl string) error {
	if errKey := validateUrlFormat(rawUrl); errKey != "" {
		return errors.NewValidationError(errors.ErrRequiredField, errKey, map[string]interface{}{"url": errKey})
	}
	if !urlMatchesPlatform(l.Platform, rawUrl) {
		return errors.NewValidationError(errors.ErrRequiredField, "url_platform_mismatch", map[string]interface{}{"url": "url_platform_mismatch"})
	}
	l.Url = rawUrl
	l.UpdatedAt = time.Now().UTC()
	return nil
}
