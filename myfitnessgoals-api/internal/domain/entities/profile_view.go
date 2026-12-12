package entities

import (
	"time"

	"github.com/google/uuid"
)

type ProfileView struct {
	Id          uuid.UUID
	TrainerId   uuid.UUID
	ViewedAt    time.Time
	UtmSource   string
	UtmMedium   string
	UtmCampaign string
}

func NewProfileView(trainerId uuid.UUID, utmSource, utmMedium, utmCampaign string) *ProfileView {
	return &ProfileView{
		Id:          uuid.New(),
		TrainerId:   trainerId,
		ViewedAt:    time.Now().UTC(),
		UtmSource:   utmSource,
		UtmMedium:   utmMedium,
		UtmCampaign: utmCampaign,
	}
}
