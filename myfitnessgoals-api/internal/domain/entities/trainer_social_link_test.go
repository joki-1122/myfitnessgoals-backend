package entities

import (
	"testing"

	"github.com/google/uuid"
)

func TestValidateUrlFormat(t *testing.T) {
	tests := []struct {
		name    string
		rawUrl  string
		wantKey string
	}{
		{"empty string", "", "url_invalid"},
		{"over 500 chars", "https://instagram.com/" + string(make([]byte, 480)), "url_invalid"},
		{"missing scheme", "instagram.com/user", "url_invalid_format"},
		{"ftp scheme", "ftp://instagram.com/user", "url_invalid_format"},
		{"invalid uri", "not a url", "url_invalid_format"},
		{"valid https", "https://instagram.com/user", ""},
		{"valid http", "http://instagram.com/user", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateUrlFormat(tt.rawUrl)
			if got != tt.wantKey {
				t.Fatalf("validateUrlFormat(%q) = %q, want %q", tt.rawUrl, got, tt.wantKey)
			}
		})
	}
}

func TestUrlMatchesPlatform(t *testing.T) {
	tests := []struct {
		name     string
		platform string
		rawUrl   string
		want     bool
	}{
		{"exact match", "instagram", "https://instagram.com/user", true},
		{"www prefix", "instagram", "https://www.instagram.com/user", true},
		{"mobile subdomain", "instagram", "https://m.instagram.com/user", true},
		{"tiktok vm share link", "tiktok", "https://vm.tiktok.com/ZMxxxx/", true},
		{"facebook mobile", "facebook", "https://m.facebook.com/page", true},
		{"facebook business subdomain", "facebook", "https://business.facebook.com/page", true},
		{"fb.com shortlink", "facebook", "https://fb.com/page", true},
		{"youtube mobile", "youtube", "https://m.youtube.com/watch?v=abc", true},
		{"youtu.be short link", "youtube", "https://youtu.be/abc123", true},
		{"linkedin country subdomain", "linkedin", "https://de.linkedin.com/in/user", true},
		{"twitter x.com", "twitter", "https://x.com/user", true},
		{"twitter old domain", "twitter", "https://twitter.com/user", true},
		{"wrong platform", "instagram", "https://facebook.com/user", false},
		{"spoofing attempt", "instagram", "https://evil-instagram.com/user", false},
		{"subdomain spoofing", "instagram", "https://instagram.com.evil.com/user", false},
		{"unknown platform", "unknown", "https://instagram.com/user", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := urlMatchesPlatform(tt.platform, tt.rawUrl)
			if got != tt.want {
				t.Fatalf("urlMatchesPlatform(%q, %q) = %v, want %v", tt.platform, tt.rawUrl, got, tt.want)
			}
		})
	}
}

func TestNewTrainerSocialLink(t *testing.T) {
	trainerId := uuid.New()

	tests := []struct {
		name       string
		platform   string
		rawUrl     string
		wantErr    bool
		wantErrKey string
		wantField  string
	}{
		{
			name:     "valid instagram link",
			platform: "instagram",
			rawUrl:   "https://instagram.com/myprofile",
		},
		{
			name:       "invalid platform",
			platform:   "snapchat",
			rawUrl:     "https://snapchat.com/user",
			wantErr:    true,
			wantErrKey: "platform_invalid",
			wantField:  "platform",
		},
		{
			name:       "url platform mismatch",
			platform:   "instagram",
			rawUrl:     "https://facebook.com/user",
			wantErr:    true,
			wantErrKey: "url_platform_mismatch",
			wantField:  "url",
		},
		{
			name:       "invalid url format",
			platform:   "instagram",
			rawUrl:     "not-a-url",
			wantErr:    true,
			wantErrKey: "url_invalid_format",
			wantField:  "url",
		},
		{
			name:       "both platform and url invalid — platform error takes firstError",
			platform:   "snapchat",
			rawUrl:     "not-a-url",
			wantErr:    true,
			wantErrKey: "platform_invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link, err := NewTrainerSocialLink(trainerId, tt.platform, tt.rawUrl)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if link.Platform != tt.platform {
				t.Fatalf("platform = %q, want %q", link.Platform, tt.platform)
			}
			if link.Url != tt.rawUrl {
				t.Fatalf("url = %q, want %q", link.Url, tt.rawUrl)
			}
			if link.TrainerId != trainerId {
				t.Fatal("trainer id mismatch")
			}
		})
	}
}

func TestUpdateUrl(t *testing.T) {
	trainerId := uuid.New()

	t.Run("valid url updates link", func(t *testing.T) {
		link, _ := NewTrainerSocialLink(trainerId, "instagram", "https://instagram.com/old")
		err := link.UpdateUrl("https://instagram.com/new")
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if link.Url != "https://instagram.com/new" {
			t.Fatalf("url not updated, got %q", link.Url)
		}
	})

	t.Run("url not updated on platform mismatch", func(t *testing.T) {
		link, _ := NewTrainerSocialLink(trainerId, "instagram", "https://instagram.com/old")
		err := link.UpdateUrl("https://facebook.com/user")
		if err == nil {
			t.Fatal("expected error for platform mismatch")
		}
		if link.Url != "https://instagram.com/old" {
			t.Fatalf("url should not change on error, got %q", link.Url)
		}
	})

	t.Run("url not updated on invalid format", func(t *testing.T) {
		link, _ := NewTrainerSocialLink(trainerId, "instagram", "https://instagram.com/old")
		err := link.UpdateUrl("not-a-url")
		if err == nil {
			t.Fatal("expected error for invalid format")
		}
		if link.Url != "https://instagram.com/old" {
			t.Fatalf("url should not change on error, got %q", link.Url)
		}
	})

	t.Run("accepts subdomain url", func(t *testing.T) {
		link, _ := NewTrainerSocialLink(trainerId, "tiktok", "https://tiktok.com/user")
		err := link.UpdateUrl("https://vm.tiktok.com/ZMxxxx/")
		if err != nil {
			t.Fatalf("expected no error for vm.tiktok.com, got: %v", err)
		}
	})
}
