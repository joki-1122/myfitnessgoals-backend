package commands

import "github.com/google/uuid"

// DuplicateProgramCommand deep-copies one of the trainer's own master
// templates into a new, independent template. Title defaults to
// "<original title> (Copy)" when nil.
type DuplicateProgramCommand struct {
	ProgramId uuid.UUID
	Title     *string
}
