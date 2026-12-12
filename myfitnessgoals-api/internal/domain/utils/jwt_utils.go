package utils

import (
	"fmt"
	"os"
	"strings"
	"time"

	"myfitnessgoals-api/internal/common/errors"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

const (
	AuthTokenLifetime    = 12 * time.Hour
	RefreshTokenLifetime = 28 * 24 * time.Hour
)

type UserClaims struct {
	AccountId               uuid.UUID `json:"account_id"`
	Email                   string    `json:"email"`
	Type                    string    `json:"type"`
	RegisteredClaims        jwt.RegisteredClaims
	HasFreeAccess           bool `json:"is_free_access"`
	CanViewInternalTrainers bool `json:"can_view_internal_trainers"`
}

func (c *UserClaims) Valid() error {
	if err := c.RegisteredClaims.Valid(); err != nil {
		return err
	}
	return nil
}

func GenerateAuthTokenPairs(
	id uuid.UUID,
	email string,
	accountType string,
	hasFreeAccess bool,
	canViewInternalTrainers ...bool,
) (authToken, refreshToken string, err error) {
	canViewInternal := false
	if len(canViewInternalTrainers) > 0 {
		canViewInternal = canViewInternalTrainers[0]
	}

	authTokenString, err := GenerateAuthToken(id, email, accountType, hasFreeAccess, canViewInternal)
	if err != nil {
		return "", "", err
	}

	refreshClaims := UserClaims{
		AccountId:               id,
		Email:                   email,
		Type:                    accountType,
		HasFreeAccess:           hasFreeAccess,
		CanViewInternalTrainers: canViewInternal,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenLifetime)), // 1 year expiration
		},
	}

	refreshTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, &refreshClaims)

	refreshToken, err = refreshTokenObj.SignedString([]byte(os.Getenv("JWT_TOKEN_SECRET")))
	if err != nil {
		return "", "", err
	}

	return authTokenString, refreshToken, nil
}

func GenerateAuthToken(
	id uuid.UUID,
	email string,
	accountType string,
	hasFreeAccess bool,
	canViewInternalTrainers ...bool,
) (string, error) {
	canViewInternal := false
	if len(canViewInternalTrainers) > 0 {
		canViewInternal = canViewInternalTrainers[0]
	}

	claims := UserClaims{
		AccountId:               id,
		Email:                   email,
		Type:                    accountType,
		HasFreeAccess:           hasFreeAccess,
		CanViewInternalTrainers: canViewInternal,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AuthTokenLifetime)),
		},
	}

	authToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	authTokenString, err := authToken.SignedString([]byte(os.Getenv("JWT_TOKEN_SECRET")))

	return authTokenString, err
}

func GetUserClaimsFromToken(tokenStr string) (*UserClaims, error) {
	if strings.HasPrefix(tokenStr, "Bearer") {
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")
	}

	secret := []byte(os.Getenv("JWT_TOKEN_SECRET"))
	claims := &UserClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		// Check if token is expired
		if ve, ok := err.(*jwt.ValidationError); ok {
			if ve.Errors&jwt.ValidationErrorExpired != 0 {
				return nil, errors.NewUnauthorizedError(
					errors.ErrTokenExpired,
					"auth_token_expired",
				)
			}
		}
		// Token is malformed or invalid
		return nil, errors.NewUnauthorizedError(
			errors.ErrTokenInvalid,
			"auth_token_invalid",
		)
	}

	if !token.Valid {
		return nil, errors.NewUnauthorizedError(
			errors.ErrTokenInvalid,
			"auth_token_invalid",
		)
	}

	return claims, nil
}
