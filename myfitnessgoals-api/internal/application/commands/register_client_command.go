package commands

type RegisterClientCommand struct {
	FirstName           string
	LastName            string
	Email               string
	Password            string
	Sex                 string
	WeightInGrams       int
	HeightInMillimeters int
	DateOfBirth         string
	Country             string
	TermsAccepted       bool
	PrivacyAccepted     bool
	HealthDataConsent   bool
	// InviteCode (optional, #356) connects the client to the trainer who shared it.
	InviteCode string
}
