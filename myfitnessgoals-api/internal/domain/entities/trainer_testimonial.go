package entities

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type TrainerTestimonial struct {
	Id         uuid.UUID
	TrainerId  uuid.UUID
	ClientName string
	Quote      string
	PhotoUrl   string
	SortOrder  int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

func NewTrainerTestimonial(trainerId uuid.UUID, clientName, quote, photoUrl string, sortOrder int) (*TrainerTestimonial, error) {
	fields := make(map[string]interface{})
	var firstError string

	if clientName == "" || len(clientName) > 100 {
		fields["client_name"] = "client_name_required"
		if firstError == "" {
			firstError = "client_name_required"
		}
	}
	if quote == "" || len(quote) > 1000 {
		fields["quote"] = "quote_required"
		if firstError == "" {
			firstError = "quote_required"
		}
	}
	if len(photoUrl) > 500 {
		fields["photo_url"] = "photo_url_too_long"
		if firstError == "" {
			firstError = "photo_url_too_long"
		}
	}
	if len(fields) > 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, firstError, fields)
	}

	return &TrainerTestimonial{
		Id:         uuid.New(),
		TrainerId:  trainerId,
		ClientName: clientName,
		Quote:      quote,
		PhotoUrl:   photoUrl,
		SortOrder:  sortOrder,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}, nil
}
