package requests

import "myfitnessgoals-api/internal/application/commands"

type RegisterClientRequest struct {
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	Email               string `json:"email"`
	Password            string `json:"password"`
	Sex                 string `json:"sex"`
	WeightInGrams       int    `json:"weight_in_grams"`
	HeightInMillimeters int    `json:"height_in_millimeters"`
	DateOfBirth         string `json:"date_of_birth"`
	Country             string `json:"country"`
	TermsAccepted       bool   `json:"terms_accepted"`
	PrivacyAccepted     bool   `json:"privacy_accepted"`
	HealthDataConsent   bool   `json:"health_data_consent"`
	InviteCode          string `json:"invite_code"`
}

func (req *RegisterClientRequest) ToRegisterClientCommand() *commands.RegisterClientCommand {
	return &commands.RegisterClientCommand{
		FirstName:           req.FirstName,
		LastName:            req.LastName,
		Email:               req.Email,
		Password:            req.Password,
		Sex:                 req.Sex,
		WeightInGrams:       req.WeightInGrams,
		HeightInMillimeters: req.HeightInMillimeters,
		DateOfBirth:         req.DateOfBirth,
		Country:             req.Country,
		TermsAccepted:       req.TermsAccepted,
		PrivacyAccepted:     req.PrivacyAccepted,
		HealthDataConsent:   req.HealthDataConsent,
		InviteCode:          req.InviteCode,
	}
}
