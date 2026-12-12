package valueobjects

import (
	"errors"
	"testing"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

func TestNewAccountAssetType(t *testing.T) {
	tests := []struct {
		name      string
		assetType string
		ext       string
		want      AccountAssetType
		wantErr   bool
	}{
		{"profile image jpg", "profile_image", ".jpg", AccountAssetTypeProfileImage, false},
		{"profile image jpeg", "profile_image", ".jpeg", AccountAssetTypeProfileImage, false},
		{"profile image png", "profile_image", ".png", AccountAssetTypeProfileImage, false},
		{"cover image jpg", "cover_image", ".jpg", AccountAssetTypeCoverImage, false},
		{"cover image jpeg", "cover_image", ".jpeg", AccountAssetTypeCoverImage, false},
		{"cover image png", "cover_image", ".png", AccountAssetTypeCoverImage, false},
		{"cover image rejects pdf", "cover_image", ".pdf", "", true},
		{"cover image rejects gif", "cover_image", ".gif", "", true},
		{"profile image rejects pdf", "profile_image", ".pdf", "", true},
		{"unknown type rejected", "banner_image", ".jpg", "", true},
		{"empty type rejected", "", ".jpg", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAccountAssetType(tt.assetType, tt.ext)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for type=%q ext=%q, got nil", tt.assetType, tt.ext)
				}
				var appErr *apperrors.AppError
				if !errors.As(err, &appErr) {
					t.Fatalf("expected *errors.AppError, got %T", err)
				}
				if appErr.Code != apperrors.ErrInvalidRequestFormat {
					t.Fatalf("expected code %q, got %q", apperrors.ErrInvalidRequestFormat, appErr.Code)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
