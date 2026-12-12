package valueobjects

import "myfitnessgoals-api/internal/common/errors"

type AccountAssetType string

const (
	AccountAssetTypeProfileImage AccountAssetType = "profile_image"
	AccountAssetTypeCoverImage   AccountAssetType = "cover_image"
)

func NewAccountAssetType(assetType, ext string) (AccountAssetType, error) {
	converted := AccountAssetType(assetType)
	if !converted.IsValid(ext) {
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_account_asset_type", map[string]interface{}{
			"type": assetType,
			"ext":  ext,
		})
	}
	return converted, nil
}

func (a AccountAssetType) IsValid(ext string) bool {
	switch a {
	case AccountAssetTypeProfileImage, AccountAssetTypeCoverImage:
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
			return true
		}
		return false
	default:
		return false
	}
}
