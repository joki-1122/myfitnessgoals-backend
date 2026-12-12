package commands

import "github.com/google/uuid"

type UpdateTrainerFreeAccessCommand struct {
	TrainerID     uuid.UUID
	HasFreeAccess bool
	AdminEmail    string
}
