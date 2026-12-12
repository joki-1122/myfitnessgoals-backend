package azuread

import (
	"fmt"
	"os"
	"sync"

	"github.com/MicahParks/keyfunc"
	"github.com/golang-jwt/jwt/v4"
)

type AzureADValidator interface {
	ValidateToken(token string) (adminEmail string, err error)
}

type validator struct {
	clientID string
	tenantID string

	mu   sync.RWMutex
	jwks *keyfunc.JWKS
}

func NewValidator() AzureADValidator {
	return &validator{
		tenantID: os.Getenv("AZURE_AD_TENANT_ID"),
		clientID: os.Getenv("AZURE_AD_CLIENT_ID"),
	}
}

func (v *validator) loadJWKS() (*keyfunc.JWKS, error) {
	// Fast path: already loaded.
	v.mu.RLock()
	if v.jwks != nil {
		j := v.jwks
		v.mu.RUnlock()
		return j, nil
	}
	v.mu.RUnlock()

	// Slow path: fetch once, only one goroutine proceeds.
	v.mu.Lock()
	defer v.mu.Unlock()

	// Double-check: another goroutine may have fetched while we waited.
	if v.jwks != nil {
		return v.jwks, nil
	}

	if v.tenantID == "" {
		return nil, fmt.Errorf("AZURE_AD_TENANT_ID is not set")
	}

	jwksURL := fmt.Sprintf("https://login.microsoftonline.com/%s/discovery/v2.0/keys", v.tenantID)
	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Azure AD JWKS: %w", err)
	}

	v.jwks = jwks
	return v.jwks, nil
}

type azureClaims struct {
	PreferredUsername string `json:"preferred_username"`
	UPN               string `json:"upn"`
	Email             string `json:"email"`
	jwt.RegisteredClaims
}

func (v *validator) ValidateToken(tokenStr string) (string, error) {
	jwks, err := v.loadJWKS()
	if err != nil {
		return "", fmt.Errorf("azure ad validator not configured: %w", err)
	}

	claims := &azureClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, jwks.Keyfunc)
	if err != nil {
		return "", fmt.Errorf("invalid azure ad token: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("azure ad token is not valid")
	}

	validAudiences := map[string]struct{}{
		v.clientID:            {},
		"api://" + v.clientID: {},
	}
	audienceValid := false
	for _, aud := range claims.Audience {
		if _, ok := validAudiences[aud]; ok {
			audienceValid = true
			break
		}
	}
	if !audienceValid {
		return "", fmt.Errorf("azure ad token audience mismatch: got %v", claims.Audience)
	}

	email := claims.PreferredUsername
	if email == "" {
		email = claims.UPN
	}
	if email == "" {
		email = claims.Email
	}
	if email == "" {
		return "", fmt.Errorf("azure ad token has no email claim")
	}

	return email, nil
}
