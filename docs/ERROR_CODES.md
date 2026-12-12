# Error Codes Reference

This document provides a reference for all error codes used in the MyFitnessGoals API.

## Error Response Format

The API uses the **RFC 9457 Problem Details** standard for error responses.

```json
{
  "type": "https://api.myfitnessgoals.app/errors/VALIDATION_ERROR",
  "title": "Validation Error",
  "status": 400,
  "detail": "Invalid email format",
  "instance": "/v1/accounts",
  "code": "VAL_INVALID_EMAIL",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "fields": {
    "email": "must be a valid email address"
  }
}
```

### Fields
- **type**: A URI reference that identifies the problem type.
- **title**: A short, human-readable summary of the problem type.
- **status**: The HTTP status code generated.
- **detail**: A human-readable explanation specific to this occurrence.
- **instance**: A URI reference that identifies the specific occurrence of the problem.
- **code**: The machine-readable error code (see table below).
- **request_id**: Unique identifier for tracing the request in logs.
- **fields**: (Optional) Validation errors keyed by field name.

---

## Error Codes

### Authentication & Authorization (`AUTH_*`)
| Code | Status | Description |
|------|--------|-------------|
| `AUTH_INVALID_CREDENTIALS` | 401 | Invalid email or password. |
| `AUTH_TOKEN_EXPIRED` | 401 | JWT authentication token has expired. |
| `AUTH_TOKEN_INVALID` | 401 | JWT token is malformed or invalid. |
| `AUTH_REFRESH_TOKEN_INVALID` | 401 | Refresh token is invalid or expired. |
| `AUTH_EMAIL_NOT_VERIFIED` | 403 | Email verification is required to access this resource. |

### Validation (`VAL_*`)
| Code | Status | Description |
|------|--------|-------------|
| `VAL_INVALID_EMAIL` | 400 | Email format is invalid. |
| `VAL_PASSWORD_TOO_SHORT` | 400 | Password does not meet length requirements. |
| `VAL_REQUIRED_FIELD` | 400 | A required field is missing. |
| `VAL_INVALID_UUID` | 400 | The provided ID is not a valid UUID. |
| `VAL_INVALID_JSON` | 400 | Request body is not valid JSON. |
| `VAL_INVALID_REQUEST_FORMAT` | 400 | General request format error. |
| `VAL_INVALID_WEIGHT` | 400 | Weight must be a positive number. |
| `VAL_INVALID_HEIGHT` | 400 | Height must be a positive number. |
| `VAL_INVALID_DATE_OF_BIRTH` | 400 | Date of birth is invalid. |
| `VAL_INVALID_DATE_FORMAT` | 400 | Date format is incorrect. |
| `VAL_INVALID_PHONE_NUMBER` | 400 | Phone number format is invalid. |
| `VAL_CONTRACT_DATE_IN_PAST` | 400 | Contract date cannot be in the past. |
| `VAL_START_DATE_AFTER_END` | 400 | Start date cannot be after end date. |

### Business Rules (`BIZ_*`)
| Code | Status | Description |
|------|--------|-------------|
| `BIZ_DUPLICATE_EMAIL` | 409 | Email address is already registered. |
| `BIZ_CONTRACT_ALREADY_EXISTS` | 409 | A contract already exists between these users. |
| `BIZ_INVALID_CONTRACT_STATE` | 409 | Action is invalid for the current contract state. |
| `BIZ_CANNOT_CANCEL_CONTRACT` | 409 | Contract cannot be cancelled in its current state. |
| `BIZ_WEB_ACCESS_TRAINER_ONLY` | 403 | Web access is restricted to trainers. |
| `BIZ_CLIENT_ONLY_ACTION` | 403 | Action restricted to clients. |
| `BIZ_TRAINER_ONLY_ACTION` | 403 | Action restricted to trainers. |
| `BIZ_UNAUTHORIZED_CONTRACT_ACCESS` | 403 | User is not a party to this contract. |

### Resources (`RES_*`)
| Code | Status | Description |
|------|--------|-------------|
| `RES_ACCOUNT_NOT_FOUND` | 404 | Account not found. |
| `RES_TRAINER_NOT_FOUND` | 404 | Trainer profile not found. |
| `RES_CLIENT_NOT_FOUND` | 404 | Client profile not found. |
| `RES_CONTRACT_NOT_FOUND` | 404 | Training contract not found. |
| `RES_ROUTINE_NOT_FOUND` | 404 | Workout routine not found. |
| `RES_EXERCISE_NOT_FOUND` | 404 | Exercise not found. |
| `RES_CHAT_NOT_FOUND` | 404 | Chat conversation not found. |

### Subscription (`SUB_*`)
| Code | Status | Description |
|------|--------|-------------|
| `SUB_SUBSCRIPTION_INACTIVE` | 403 | User does not have an active subscription. |
| `SUB_SUBSCRIPTION_NOT_FOUND` | 404 | Subscription record not found. |
| `SUB_INVALID_PLAN` | 400 | Selected subscription plan is invalid. |
| `SUB_PAYMENT_FAILED` | 402 | Payment processing failed. |
| `SUB_CUSTOMER_NOT_FOUND` | 404 | Payment provider customer record not found. |

### External Services (`EXT_*`)
| Code | Status | Description |
|------|--------|-------------|
| `EXT_DATABASE_ERROR` | 500 | Database operation failed. |
| `EXT_CACHE_ERROR` | 500 | Cache operation failed. |
| `EXT_STORAGE_ERROR` | 500 | File storage operation failed. |
| `EXT_EMAIL_SERVICE_ERROR` | 503 | Email delivery service failed. |
| `EXT_STRIPE_ERROR` | 503 | Payment provider error. |
| `EXT_FIREBASE_ERROR` | 503 | Push notification/Firebase error. |
| `EXT_PAYMENT_SERVICE_ERROR` | 503 | Internal payment service error. |
