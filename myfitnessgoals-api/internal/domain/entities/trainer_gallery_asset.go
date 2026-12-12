package entities

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type GalleryAssetType string

const (
	GalleryAssetTypeImage GalleryAssetType = "image"
	GalleryAssetTypeVideo GalleryAssetType = "video"
)

type TrainerGalleryAsset struct {
	Id        uuid.UUID
	TrainerId uuid.UUID
	Url       string
	Type      GalleryAssetType
	SortOrder int
	Caption   string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewTrainerGalleryAsset(trainerId uuid.UUID, assetUrl string, assetType GalleryAssetType, sortOrder int, caption string) (*TrainerGalleryAsset, error) {
	if assetType != GalleryAssetTypeImage && assetType != GalleryAssetTypeVideo {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "asset_type_invalid", map[string]interface{}{"field": "type"})
	}
	if len(caption) > 200 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "caption_too_long", map[string]interface{}{"field": "caption", "max": 200})
	}

	return &TrainerGalleryAsset{
		Id:        uuid.New(),
		TrainerId: trainerId,
		Url:       assetUrl,
		Type:      assetType,
		SortOrder: sortOrder,
		Caption:   caption,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}
