package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"
)

var anonymousExactRoutes = map[string]struct{}{
	"/api/v1/accounts/login":           {},
	"/api/v1/clients/register":         {},
	"/api/v1/trainers/register":        {},
	"/api/v1/accounts/forgot-password": {},
	"/api/v1/accounts/refresh-token":   {},
	"/api/v1/subscriptions/webhook":    {},
	"/":                                {},
	"/health":                          {},
	"/panic":                           {},
	"/api/v1/admin/auth":               {},
}

var anonymousPrefixRoutes = []string{
	"/api/v1/images",
	"/api/v1/accounts/confirm-email",
	"/api/v1/accounts/reset-password",
	"/p/",
}

// ShouldSkipAuth checks if a route should bypass authentication
func ShouldSkipAuth(c echo.Context) bool {
	path := c.Request().URL.Path

	if _, ok := anonymousExactRoutes[path]; ok {
		return true
	}

	for _, prefix := range anonymousPrefixRoutes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	// Public portfolio endpoints: GET /api/v1/trainer-tags, GET /api/v1/trainers/:id/portfolio
	if path == "/api/v1/trainer-tags" {
		return true
	}
	// #356: GET /api/v1/invites/:code is public; POST .../join is not.
	if c.Request().Method == "GET" && strings.HasPrefix(path, "/api/v1/invites/") {
		return true
	}
	if c.Request().Method == "GET" && strings.HasSuffix(path, "/portfolio") && strings.HasPrefix(path, "/api/v1/trainers/") && path != "/api/v1/trainers/me/portfolio" {
		return true
	}

	return false
}
