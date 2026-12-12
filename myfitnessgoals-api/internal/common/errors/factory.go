package errors

// Factory functions for creating standardized errors.
// These functions provide a convenient way to create AppError instances
// with the correct error type and HTTP status code.

// NewValidationError creates a validation error with field-level details
func NewValidationError(code, message string, fields map[string]interface{}) *AppError {
	return &AppError{
		Code:       code,
		Type:       ValidationError,
		Message:    message,
		HTTPStatus: 400, // Bad Request
		Fields:     fields,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(code, message string) *AppError {
	return &AppError{
		Code:       code,
		Type:       NotFoundError,
		Message:    message,
		HTTPStatus: 404, // Not Found
	}
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(code, message string) *AppError {
	return &AppError{
		Code:       code,
		Type:       UnauthorizedError,
		Message:    message,
		HTTPStatus: 401, // Unauthorized
	}
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(code, message string) *AppError {
	return &AppError{
		Code:       code,
		Type:       ForbiddenError,
		Message:    message,
		HTTPStatus: 403, // Forbidden
	}
}

// NewConflictError creates a conflict error
func NewConflictError(code, message string) *AppError {
	return &AppError{
		Code:       code,
		Type:       ConflictError,
		Message:    message,
		HTTPStatus: 409, // Conflict
	}
}

// NewPaymentRequiredError creates a payment required error
func NewPaymentRequiredError(code, message string) *AppError {
	return &AppError{
		Code:       code,
		Type:       PaymentRequiredError,
		Message:    message,
		HTTPStatus: 402, // Payment Required
	}
}

// NewInternalError creates an internal server error with a cause
func NewInternalError(code, message string, cause error) *AppError {
	return &AppError{
		Code:       code,
		Type:       InternalError,
		Message:    message,
		HTTPStatus: 500, // Internal Server Error
		Cause:      cause,
	}
}

// NewExternalServiceError creates an external service error with a cause
func NewExternalServiceError(code, message string, cause error) *AppError {
	return &AppError{
		Code:       code,
		Type:       ExternalServiceError,
		Message:    message,
		HTTPStatus: 503, // Service Unavailable
		Cause:      cause,
	}
}

// NewInvalidRequestFormatError creates an error for malformed request bodies (JSON parsing, binding failures).
// This is the modern replacement for errdef.NewInvalidRequestFormat.
func NewInvalidRequestFormatError(cause error) *AppError {
	return &AppError{
		Code:       ErrInvalidRequestFormat,
		Type:       ValidationError,
		Message:    "invalid_request_format",
		HTTPStatus: 400,
		Cause:      cause,
	}
}

// NewInvalidUUIDError creates an error for invalid UUID format in path parameters or request body.
func NewInvalidUUIDError(paramName string, cause error) *AppError {
	return &AppError{
		Code:       ErrInvalidUUID,
		Type:       ValidationError,
		Message:    "invalid_uuid_format",
		HTTPStatus: 400,
		Fields: map[string]interface{}{
			"field": paramName,
		},
		Cause: cause,
	}
}
