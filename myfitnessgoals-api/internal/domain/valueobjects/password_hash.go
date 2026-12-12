package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

type PasswordHash string

func NewPasswordHash(password string) (PasswordHash, error) {

	if err := validatePassword(password); err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return PasswordHash(hash), nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return errors.NewValidationError(
			errors.ErrPasswordTooShort,
			"password_too_short", // translation key
			map[string]interface{}{
				"field":      "password",
				"min_length": 8,
			},
		)
	}

	if !hasUpperCase(password) {
		return errors.NewValidationError(
			errors.ErrPasswordTooShort,
			"password_missing_uppercase", // translation key
			map[string]interface{}{
				"field": "password",
			},
		)
	}

	if !hasLowerCase(password) {
		return errors.NewValidationError(
			errors.ErrPasswordTooShort,
			"password_missing_lowercase", // translation key
			map[string]interface{}{
				"field": "password",
			},
		)
	}

	if !hasDigit(password) {
		return errors.NewValidationError(
			errors.ErrPasswordTooShort,
			"password_missing_digit", // translation key
			map[string]interface{}{
				"field": "password",
			},
		)
	}

	if !hasSpecialCharacter(password) {
		return errors.NewValidationError(
			errors.ErrPasswordTooShort,
			"password_missing_special_char", // translation key
			map[string]interface{}{
				"field": "password",
			},
		)
	}

	return nil
}

func hasUpperCase(password string) bool {
	return regexp.MustCompile(`[A-Z]`).MatchString(password)
}

func hasLowerCase(password string) bool {
	return regexp.MustCompile(`[a-z]`).MatchString(password)
}

func hasDigit(password string) bool {
	return regexp.MustCompile(`\d`).MatchString(password)
}

func hasSpecialCharacter(password string) bool {
	return regexp.MustCompile(`[!@#$%^&*()\-_+=\[\]{};:'",.<>/?\\|~` + "`" + `]`).MatchString(password)
}
