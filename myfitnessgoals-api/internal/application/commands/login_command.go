package commands

type LoginCommand struct {
	Email    string
	Password string
}

type LoginResult struct {
	AuthToken               string
	RefreshToken            string
	AccountType             string
	CanViewInternalTrainers bool
	// EmailConfirmed lets the app show the "confirm your email" banner (#355).
	EmailConfirmed bool
}
