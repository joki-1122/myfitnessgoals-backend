package commands

import "github.com/google/uuid"

type UpdateTrainerInternalCommand struct {
	TrainerID  uuid.UUID
	IsInternal bool
	AdminEmail string
}

type UpdateTrainerVerifiedCommand struct {
	TrainerID  uuid.UUID
	IsVerified bool
	AdminEmail string
}

type UpdateTrainerFeaturedCommand struct {
	TrainerID  uuid.UUID
	IsFeatured bool
	AdminEmail string
}

type UpdateAccountInternalTrainerAccessCommand struct {
	AccountID               uuid.UUID
	AccountEmail            string
	CanViewInternalTrainers bool
	AdminEmail              string
}
