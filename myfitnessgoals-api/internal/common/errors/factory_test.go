package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewValidationError(t *testing.T) {
	fields := map[string]interface{}{
		"email":    "invalid format",
		"password": "too short",
	}

	err := NewValidationError(ErrInvalidEmail, "Validation failed", fields)

	assert.Equal(t, ErrInvalidEmail, err.Code)
	assert.Equal(t, ValidationError, err.Type)
	assert.Equal(t, "Validation failed", err.Message)
	assert.Equal(t, 400, err.HTTPStatus)
	assert.Equal(t, fields, err.Fields)
	assert.Nil(t, err.Cause)
}

func TestNewNotFoundError(t *testing.T) {
	err := NewNotFoundError(ErrAccountNotFound, "Account not found")

	assert.Equal(t, ErrAccountNotFound, err.Code)
	assert.Equal(t, NotFoundError, err.Type)
	assert.Equal(t, "Account not found", err.Message)
	assert.Equal(t, 404, err.HTTPStatus)
	assert.Nil(t, err.Fields)
	assert.Nil(t, err.Cause)
}

func TestNewUnauthorizedError(t *testing.T) {
	err := NewUnauthorizedError(ErrInvalidCredentials, "Invalid credentials")

	assert.Equal(t, ErrInvalidCredentials, err.Code)
	assert.Equal(t, UnauthorizedError, err.Type)
	assert.Equal(t, "Invalid credentials", err.Message)
	assert.Equal(t, 401, err.HTTPStatus)
}

func TestNewForbiddenError(t *testing.T) {
	err := NewForbiddenError(ErrWebAccessTrainerOnly, "Web access restricted to trainers")

	assert.Equal(t, ErrWebAccessTrainerOnly, err.Code)
	assert.Equal(t, ForbiddenError, err.Type)
	assert.Equal(t, "Web access restricted to trainers", err.Message)
	assert.Equal(t, 403, err.HTTPStatus)
}

func TestNewConflictError(t *testing.T) {
	err := NewConflictError(ErrDuplicateEmail, "Email already exists")

	assert.Equal(t, ErrDuplicateEmail, err.Code)
	assert.Equal(t, ConflictError, err.Type)
	assert.Equal(t, "Email already exists", err.Message)
	assert.Equal(t, 409, err.HTTPStatus)
}

func TestNewPaymentRequiredError(t *testing.T) {
	err := NewPaymentRequiredError(ErrSubscriptionInactive, "Subscription inactive")

	assert.Equal(t, ErrSubscriptionInactive, err.Code)
	assert.Equal(t, PaymentRequiredError, err.Type)
	assert.Equal(t, "Subscription inactive", err.Message)
	assert.Equal(t, 402, err.HTTPStatus)
}

func TestNewInternalError(t *testing.T) {
	cause := errors.New("database connection failed")
	err := NewInternalError(ErrDatabaseError, "Internal server error", cause)

	assert.Equal(t, ErrDatabaseError, err.Code)
	assert.Equal(t, InternalError, err.Type)
	assert.Equal(t, "Internal server error", err.Message)
	assert.Equal(t, 500, err.HTTPStatus)
	assert.Equal(t, cause, err.Cause)
}

func TestNewExternalServiceError(t *testing.T) {
	cause := errors.New("stripe API timeout")
	err := NewExternalServiceError(ErrStripeError, "Payment service unavailable", cause)

	assert.Equal(t, ErrStripeError, err.Code)
	assert.Equal(t, ExternalServiceError, err.Type)
	assert.Equal(t, "Payment service unavailable", err.Message)
	assert.Equal(t, 503, err.HTTPStatus)
	assert.Equal(t, cause, err.Cause)
}

func TestFactories_AllErrorCodes(t *testing.T) {
	// Test that all defined error codes can be used with factories
	testCases := []struct {
		name    string
		code    string
		factory func() *AppError
	}{
		// Auth codes
		{"auth invalid credentials", ErrInvalidCredentials, func() *AppError {
			return NewUnauthorizedError(ErrInvalidCredentials, "test")
		}},
		{"auth token expired", ErrTokenExpired, func() *AppError {
			return NewUnauthorizedError(ErrTokenExpired, "test")
		}},
		{"auth token invalid", ErrTokenInvalid, func() *AppError {
			return NewUnauthorizedError(ErrTokenInvalid, "test")
		}},

		// Validation codes
		{"validation invalid email", ErrInvalidEmail, func() *AppError {
			return NewValidationError(ErrInvalidEmail, "test", nil)
		}},
		{"validation password short", ErrPasswordTooShort, func() *AppError {
			return NewValidationError(ErrPasswordTooShort, "test", nil)
		}},

		// Resource not found codes
		{"resource account not found", ErrAccountNotFound, func() *AppError {
			return NewNotFoundError(ErrAccountNotFound, "test")
		}},
		{"resource trainer not found", ErrTrainerNotFound, func() *AppError {
			return NewNotFoundError(ErrTrainerNotFound, "test")
		}},

		// Business rule codes
		{"business invalid contract state", ErrInvalidContractState, func() *AppError {
			return NewValidationError(ErrInvalidContractState, "test", nil)
		}},
		{"business duplicate email", ErrDuplicateEmail, func() *AppError {
			return NewConflictError(ErrDuplicateEmail, "test")
		}},

		// Subscription codes
		{"subscription inactive", ErrSubscriptionInactive, func() *AppError {
			return NewPaymentRequiredError(ErrSubscriptionInactive, "test")
		}},

		// External service codes
		{"external database error", ErrDatabaseError, func() *AppError {
			return NewInternalError(ErrDatabaseError, "test", nil)
		}},
		{"external stripe error", ErrStripeError, func() *AppError {
			return NewExternalServiceError(ErrStripeError, "test", nil)
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.factory()
			assert.Equal(t, tc.code, err.Code)
			assert.NotNil(t, err)
		})
	}
}

func TestFactories_HTTPStatusMapping(t *testing.T) {
	tests := []struct {
		name       string
		factory    func() *AppError
		wantStatus int
	}{
		{"validation → 400", func() *AppError { return NewValidationError("code", "msg", nil) }, 400},
		{"unauthorized → 401", func() *AppError { return NewUnauthorizedError("code", "msg") }, 401},
		{"payment required → 402", func() *AppError { return NewPaymentRequiredError("code", "msg") }, 402},
		{"forbidden → 403", func() *AppError { return NewForbiddenError("code", "msg") }, 403},
		{"not found → 404", func() *AppError { return NewNotFoundError("code", "msg") }, 404},
		{"conflict → 409", func() *AppError { return NewConflictError("code", "msg") }, 409},
		{"internal → 500", func() *AppError { return NewInternalError("code", "msg", nil) }, 500},
		{"external service → 503", func() *AppError { return NewExternalServiceError("code", "msg", nil) }, 503},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.factory()
			assert.Equal(t, tt.wantStatus, err.HTTPStatus)
		})
	}
}
