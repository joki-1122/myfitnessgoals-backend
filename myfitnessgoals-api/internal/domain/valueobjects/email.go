package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
	"regexp"
	"strings"
)

type Email string

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func NewEmail(email string) (Email, error) {
	email = NormalizeEmail(email)

	if !isValidEmail(email) {
		return "", errors.NewValidationError(
			errors.ErrInvalidEmail,
			"email_invalid", // translation key
			map[string]interface{}{
				"field": "email",
			},
		)
	}

	return Email(email), nil
}

func isValidEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}
