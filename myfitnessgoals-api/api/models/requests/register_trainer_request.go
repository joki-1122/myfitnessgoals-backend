package requests

import "myfitnessgoals-api/internal/application/commands"

type RegisterTrainerRequest struct {
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	Sex               string `json:"sex"`
	DateOfBirth       string `json:"date_of_birth"`
	Country           string `json:"country"`
	TermsAccepted     bool   `json:"terms_accepted"`
	PrivacyAccepted   bool   `json:"privacy_accepted"`
	HealthDataConsent bool   `json:"health_data_consent"`
	ReferralCode      string `json:"referral_code"`
}

func (req *RegisterTrainerRequest) ToRegisterTrainerCommand() *commands.RegisterTrainerCommand {
	return &commands.RegisterTrainerCommand{
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		Email:             req.Email,
		Password:          req.Password,
		Sex:               req.Sex,
		DateOfBirth:       req.DateOfBirth,
		Country:           req.Country,
		TermsAccepted:     req.TermsAccepted,
		PrivacyAccepted:   req.PrivacyAccepted,
		HealthDataConsent: req.HealthDataConsent,
		ReferralCode:      req.ReferralCode,
	}
}
