package contextutils

import (
	"context"
)

type contextKey string

const (
	authTokenKey = contextKey("auth_token")
	languageKey  = contextKey("language")
	requestIdKey = contextKey("request_id")
	userIdKey    = contextKey("user_id")
	userAgent    = contextKey("user_agent")
)

func SetAuthToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, authTokenKey, token)
}

func SetLanguage(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, languageKey, lang)
}

func SetRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIdKey, id)
}

func SetUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userIdKey, id)
}

func SetUserAgent(ctx context.Context, agent string) context.Context {
	return context.WithValue(ctx, userAgent, agent)
}

func GetAuthToken(ctx context.Context) (string, bool) {
	authToken, ok := ctx.Value(authTokenKey).(string)
	return authToken, ok
}

func GetLanguage(ctx context.Context) string {
	if lang, ok := ctx.Value(languageKey).(string); ok {
		return lang
	}

	// Default language
	return "en"
}

func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIdKey).(string); ok {
		return id
	}
	return ""
}

func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(userIdKey).(string); ok {
		return id
	}
	return ""
}

func IsIOS(ctx context.Context) bool {
	agentVal := ctx.Value(userAgent)
	if agentVal == nil {
		return false
	}

	if agentVal == "mobile-app (iOS)" {
		return true
	}

	return false
}

func IsAndroid(ctx context.Context) bool {
	agentVal := ctx.Value(userAgent)
	if agentVal == nil {
		return false
	}

	if agentVal == "mobile-app (Android)" {
		return true
	}
	return false
}

func IsMobile(ctx context.Context) bool {
	if IsAndroid(ctx) || IsIOS(ctx) {
		return true
	}
	return false
}
