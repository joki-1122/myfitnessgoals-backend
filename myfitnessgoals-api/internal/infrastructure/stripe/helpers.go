package stripe

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v82"

	apperrors "myfitnessgoals-api/internal/common/errors"
)

// parseUserID extracts user UUID from Stripe metadata.
func parseUserID(metadata map[string]string) (uuid.UUID, error) {
	userIDStr := metadata["user_id"]
	if userIDStr == "" {
		return uuid.Nil, errors.New("user_id not found in metadata")
	}
	return uuid.Parse(userIDStr)
}

// MapStripeError converts Stripe SDK errors to domain AppErrors.
// This provides consistent error handling across all Stripe operations.
func MapStripeError(err error, operation string) error {
	if err == nil {
		return nil
	}

	var stripeErr *stripe.Error
	if !errors.As(err, &stripeErr) {
		// Not a Stripe error - return as external service error
		return apperrors.NewExternalServiceError(
			apperrors.ErrStripeError,
			operation+" failed",
			err,
		)
	}

	switch stripeErr.Type {
	case stripe.ErrorTypeCard:
		// Card errors (declined, expired, etc.) - validation error
		return apperrors.NewValidationError(
			apperrors.ErrPaymentFailed,
			mapCardDeclineMessage(stripeErr.Code),
			map[string]interface{}{
				"decline_code": string(stripeErr.DeclineCode),
				"stripe_code":  string(stripeErr.Code),
			},
		)

	case stripe.ErrorTypeInvalidRequest:
		// Invalid parameters sent to Stripe
		if stripeErr.HTTPStatusCode == http.StatusNotFound {
			return apperrors.NewNotFoundError(
				apperrors.ErrCustomerNotFound,
				"stripe_resource_not_found",
			)
		}
		// Check for authentication errors (wrong API key returns invalid_request)
		if stripeErr.HTTPStatusCode == http.StatusUnauthorized {
			return apperrors.NewInternalError(
				apperrors.ErrStripeError,
				"payment service configuration error",
				err,
			)
		}
		return apperrors.NewValidationError(
			apperrors.ErrInvalidPlan,
			"invalid stripe request: "+stripeErr.Msg,
			map[string]interface{}{
				"param": stripeErr.Param,
			},
		)

	case stripe.ErrorTypeAPI:
		// Stripe API error - check for rate limiting (429)
		if stripeErr.HTTPStatusCode == http.StatusTooManyRequests {
			return apperrors.NewExternalServiceError(
				apperrors.ErrPaymentServiceError,
				"payment service temporarily unavailable",
				err,
			)
		}
		return apperrors.NewExternalServiceError(
			apperrors.ErrPaymentServiceError,
			"payment service error",
			err,
		)

	case stripe.ErrorTypeIdempotency:
		// Idempotency error - client should retry with different key
		return apperrors.NewConflictError(
			apperrors.ErrStripeError,
			"duplicate_request",
		)

	default:
		return apperrors.NewExternalServiceError(
			apperrors.ErrStripeError,
			operation+" failed",
			err,
		)
	}
}

// mapCardDeclineMessage returns a user-friendly message for card decline codes.
func mapCardDeclineMessage(code stripe.ErrorCode) string {
	switch code {
	case stripe.ErrorCodeCardDeclined:
		return "card_declined"
	case stripe.ErrorCodeExpiredCard:
		return "card_expired"
	case stripe.ErrorCodeIncorrectCVC:
		return "incorrect_cvc"
	case stripe.ErrorCodeInsufficientFunds:
		return "insufficient_funds"
	case stripe.ErrorCodeProcessingError:
		return "processing_error"
	default:
		return "payment_failed"
	}
}
