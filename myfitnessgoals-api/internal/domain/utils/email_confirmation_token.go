package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

// EmailConfirmationTokenLifetime is how long a confirmation link stays valid.
const EmailConfirmationTokenLifetime = 30 * 24 * time.Hour

const emailConfirmationPurpose = "email_confirmation"

// ErrInvalidConfirmationToken is returned for a malformed, tampered or
// wrong-purpose confirmation token.
var ErrInvalidConfirmationToken = fmt.Errorf("invalid email confirmation token")

// ErrExpiredConfirmationToken is returned for a confirmation token past its lifetime.
var ErrExpiredConfirmationToken = fmt.Errorf("expired email confirmation token")

type emailConfirmationClaims struct {
	AccountId uuid.UUID `json:"account_id"`
	Email     string    `json:"email"`
	Purpose   string    `json:"purpose"`
	jwt.RegisteredClaims
}

// emailConfirmationKey derives a dedicated signing key from JWT_TOKEN_SECRET.
// A different key means a confirmation token (which travels in an email) can
// never be accepted as an API auth token, and vice versa.
func emailConfirmationKey() []byte {
	mac := hmac.New(sha256.New, []byte(os.Getenv("JWT_TOKEN_SECRET")))
	mac.Write([]byte("email-confirmation-v1"))
	return mac.Sum(nil)
}

// GenerateEmailConfirmationToken returns a signed, time-limited token that
// confirms email for the account. The email is part of the token, so changing
// the email invalidates links sent to the old address.
func GenerateEmailConfirmationToken(accountId uuid.UUID, email string, now time.Time) (string, error) {
	claims := emailConfirmationClaims{
		AccountId: accountId,
		Email:     strings.ToLower(strings.TrimSpace(email)),
		Purpose:   emailConfirmationPurpose,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(EmailConfirmationTokenLifetime)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(emailConfirmationKey())
}

// ParseEmailConfirmationToken validates the token and returns the account id
// and email it was issued for.
func ParseEmailConfirmationToken(token string) (uuid.UUID, string, error) {
	claims := &emailConfirmationClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidConfirmationToken
		}
		return emailConfirmationKey(), nil
	})
	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok && ve.Errors&jwt.ValidationErrorExpired != 0 {
			return uuid.Nil, "", ErrExpiredConfirmationToken
		}
		return uuid.Nil, "", ErrInvalidConfirmationToken
	}
	if !parsed.Valid || claims.Purpose != emailConfirmationPurpose || claims.AccountId == uuid.Nil || claims.Email == "" {
		return uuid.Nil, "", ErrInvalidConfirmationToken
	}
	return claims.AccountId, claims.Email, nil
}
