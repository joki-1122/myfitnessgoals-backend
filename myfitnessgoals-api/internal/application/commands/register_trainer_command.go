package commands

type RegisterTrainerCommand struct {
	FirstName         string
	LastName          string
	Email             string
	Password          string
	Sex               string
	DateOfBirth       string
	Country           string
	TermsAccepted     bool
	PrivacyAccepted   bool
	HealthDataConsent bool
	ReferralCode      string
}
