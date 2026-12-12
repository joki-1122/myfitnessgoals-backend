package requests

import "myfitnessgoals-api/internal/application/commands"

type UpdateProfileRequest struct {
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	DateOfBirth string  `json:"date_of_birth"`
	UnitSystem  *string `json:"unit_system,omitempty"`
}

func (r *UpdateProfileRequest) ToCommand() commands.UpdateProfileCommand {
	return commands.UpdateProfileCommand{
		FirstName:   r.FirstName,
		LastName:    r.LastName,
		DateOfBirth: r.DateOfBirth,
		UnitSystem:  r.UnitSystem,
	}
}
