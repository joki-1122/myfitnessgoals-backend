package entities

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type TrainerTag struct {
	Id        uuid.UUID
	Slug      string
	NameEn    string
	NameHr    string
	Category  string
	Icon      string
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

var validTagCategories = map[string]bool{
	"training_type": true,
	"specialty":     true,
	"population":    true,
	"goal":          true,
}

func NewTrainerTag(slug, nameEn, nameHr, category, icon string, sortOrder int) (*TrainerTag, error) {
	fields := make(map[string]interface{})
	var firstError string

	if slug == "" || len(slug) > 50 {
		fields["slug"] = "slug_invalid"
		if firstError == "" {
			firstError = "slug_invalid"
		}
	}
	if nameEn == "" || len(nameEn) > 100 {
		fields["name_en"] = "name_en_required"
		if firstError == "" {
			firstError = "name_en_required"
		}
	}
	if nameHr == "" || len(nameHr) > 100 {
		fields["name_hr"] = "name_hr_required"
		if firstError == "" {
			firstError = "name_hr_required"
		}
	}
	if !validTagCategories[category] {
		fields["category"] = "category_invalid"
		if firstError == "" {
			firstError = "category_invalid"
		}
	}
	if len(fields) > 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, firstError, fields)
	}

	return &TrainerTag{
		Id:        uuid.New(),
		Slug:      slug,
		NameEn:    nameEn,
		NameHr:    nameHr,
		Category:  category,
		Icon:      icon,
		SortOrder: sortOrder,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}, nil
}
