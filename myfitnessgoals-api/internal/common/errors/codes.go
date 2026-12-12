package errors

// Error codes are categorized by prefix for easy identification:
// AUTH_* - Authentication and authorization errors
// VAL_*  - Validation errors
// RES_*  - Resource not found errors
// BIZ_*  - Business rule violations
// SUB_*  - Subscription and payment errors
// EXT_*  - External service errors

const (
	// Authentication and Authorization Errors (AUTH_*)
	ErrInvalidCredentials  = "AUTH_INVALID_CREDENTIALS"
	ErrTokenExpired        = "AUTH_TOKEN_EXPIRED"
	ErrTokenInvalid        = "AUTH_TOKEN_INVALID"
	ErrEmailNotVerified    = "AUTH_EMAIL_NOT_VERIFIED"
	ErrRefreshTokenInvalid = "AUTH_REFRESH_TOKEN_INVALID"

	// Validation Errors (VAL_*)
	ErrInvalidEmail         = "VAL_INVALID_EMAIL"
	ErrInvalidWeight        = "VAL_INVALID_WEIGHT"
	ErrInvalidHeight        = "VAL_INVALID_HEIGHT"
	ErrInvalidDateOfBirth   = "VAL_INVALID_DATE_OF_BIRTH"
	ErrRequiredField        = "VAL_REQUIRED_FIELD"
	ErrPasswordTooShort     = "VAL_PASSWORD_TOO_SHORT"
	ErrInvalidPhoneNumber   = "VAL_INVALID_PHONE_NUMBER"
	ErrInvalidDateFormat    = "VAL_INVALID_DATE_FORMAT"
	ErrContractDateInPast   = "VAL_CONTRACT_DATE_IN_PAST"
	ErrInvalidRequestFormat = "VAL_INVALID_REQUEST_FORMAT"
	ErrStartDateAfterEnd    = "VAL_START_DATE_AFTER_END"
	ErrInvalidUUID          = "VAL_INVALID_UUID"
	ErrInvalidReplyTarget   = "VAL_INVALID_REPLY_TARGET"
	ErrAttachmentTooLarge   = "VAL_ATTACHMENT_TOO_LARGE"
	ErrTooManyAttachments   = "VAL_TOO_MANY_ATTACHMENTS"
	ErrInvalidAttachment    = "VAL_INVALID_ATTACHMENT"
	ErrInvalidJSON          = "VAL_INVALID_JSON"

	// Resource Not Found Errors (RES_*)
	ErrAccountNotFound           = "RES_ACCOUNT_NOT_FOUND"
	ErrTrainerNotFound           = "RES_TRAINER_NOT_FOUND"
	ErrClientNotFound            = "RES_CLIENT_NOT_FOUND"
	ErrContractNotFound          = "RES_CONTRACT_NOT_FOUND"
	ErrRoutineNotFound           = "RES_ROUTINE_NOT_FOUND"
	ErrProgramNotFound           = "RES_PROGRAM_NOT_FOUND"
	ErrProgramAssignmentNotFound = "RES_PROGRAM_ASSIGNMENT_NOT_FOUND"
	ErrScheduledSessionNotFound  = "RES_SCHEDULED_SESSION_NOT_FOUND"
	ErrWorkoutNotFound           = "RES_WORKOUT_NOT_FOUND"
	ErrExerciseNotFound          = "RES_EXERCISE_NOT_FOUND"
	ErrChatNotFound              = "RES_CHAT_NOT_FOUND"
	ErrMessageKeyBackupNotFound  = "RES_MESSAGE_KEY_BACKUP_NOT_FOUND"
	ErrInvoiceNotFound           = "RES_INVOICE_NOT_FOUND"
	ErrProfileNotFound           = "RES_PROFILE_NOT_FOUND"
	ErrTagNotFound               = "RES_TAG_NOT_FOUND"
	ErrSocialLinkNotFound        = "RES_SOCIAL_LINK_NOT_FOUND"
	ErrGalleryAssetNotFound      = "RES_GALLERY_ASSET_NOT_FOUND"
	ErrTestimonialNotFound       = "RES_TESTIMONIAL_NOT_FOUND"
	ErrMessageNotFound           = "RES_MESSAGE_NOT_FOUND"

	// Business Rule Violations (BIZ_*)
	ErrInvalidContractState            = "BIZ_INVALID_CONTRACT_STATE"
	ErrContractAlreadyExists           = "BIZ_CONTRACT_ALREADY_EXISTS"
	ErrCannotCancelContract            = "BIZ_CANNOT_CANCEL_CONTRACT"
	ErrWebAccessTrainerOnly            = "BIZ_WEB_ACCESS_TRAINER_ONLY"
	ErrAdminAccessRequired             = "BIZ_ADMIN_ACCESS_REQUIRED"
	ErrDuplicateEmail                  = "BIZ_DUPLICATE_EMAIL"
	ErrClientOnlyAction                = "BIZ_CLIENT_ONLY_ACTION"
	ErrTrainerOnlyAction               = "BIZ_TRAINER_ONLY_ACTION"
	ErrUnauthorizedContractAccess      = "BIZ_UNAUTHORIZED_CONTRACT_ACCESS"
	ErrUnauthorizedProgramAccess       = "BIZ_UNAUTHORIZED_PROGRAM_ACCESS"
	ErrMessageDeleteForbidden          = "BIZ_MESSAGE_DELETE_FORBIDDEN"
	ErrChatAccessForbidden             = "BIZ_CHAT_ACCESS_FORBIDDEN"
	ErrCountryNotAllowed               = "BIZ_COUNTRY_NOT_ALLOWED"
	ErrRoutineAlreadyAssigned          = "BIZ_ROUTINE_ALREADY_ASSIGNED"
	ErrProgramAlreadyScheduled         = "BIZ_PROGRAM_ALREADY_SCHEDULED"
	ErrSessionNotReschedulable         = "BIZ_SESSION_NOT_RESCHEDULABLE"
	ErrSessionAlreadyCompleted         = "BIZ_SESSION_ALREADY_COMPLETED"
	ErrSessionDateConflict             = "BIZ_SESSION_DATE_CONFLICT"
	ErrProgramNotActive                = "BIZ_PROGRAM_NOT_ACTIVE"
	ErrProgramAssignmentNotCancellable = "BIZ_PROGRAM_ASSIGNMENT_NOT_CANCELLABLE"
	ErrProgramStructureLocked          = "BIZ_PROGRAM_STRUCTURE_LOCKED"
	ErrWeekdayNotATrainingDay          = "BIZ_WEEKDAY_NOT_A_TRAINING_DAY"
	ErrWeekdayAlreadyInUse             = "BIZ_WEEKDAY_ALREADY_IN_USE"
	ErrProfileNotPublished             = "BIZ_PROFILE_NOT_PUBLISHED"
	ErrProfileAlreadyExists            = "BIZ_PROFILE_ALREADY_EXISTS"
	ErrSlugAlreadyTaken                = "BIZ_SLUG_ALREADY_TAKEN"
	ErrInviteCodeTaken                 = "BIZ_INVITE_CODE_TAKEN"
	ErrGalleryLimitReached             = "BIZ_GALLERY_LIMIT_REACHED"
	ErrTestimonialLimitReached         = "BIZ_TESTIMONIAL_LIMIT_REACHED"
	ErrClientLimitReached              = "BIZ_CLIENT_LIMIT_REACHED"
	ErrSocialLinkLimitReached          = "BIZ_SOCIAL_LINK_LIMIT_REACHED"
	ErrTagLimitReached                 = "BIZ_TAG_LIMIT_REACHED"
	ErrPlatformAlreadyLinked           = "BIZ_PLATFORM_ALREADY_LINKED"
	ErrSlugChangeLimitReached          = "BIZ_SLUG_CHANGE_LIMIT_REACHED"
	ErrInvalidFileType                 = "VAL_INVALID_FILE_TYPE"
	ErrFileTooLarge                    = "VAL_FILE_TOO_LARGE"

	// Subscription and Payment Errors (SUB_*)
	ErrSubscriptionInactive          = "SUB_SUBSCRIPTION_INACTIVE"
	ErrSubscriptionNotFound          = "SUB_SUBSCRIPTION_NOT_FOUND"
	ErrInvalidPlan                   = "SUB_INVALID_PLAN"
	ErrPaymentFailed                 = "SUB_PAYMENT_FAILED"
	ErrCustomerNotFound              = "SUB_CUSTOMER_NOT_FOUND"
	ErrSubscriptionPlanAlreadyActive = "SUB_PLAN_ALREADY_ACTIVE"

	// External Service Errors (EXT_*)
	ErrDatabaseError       = "EXT_DATABASE_ERROR"
	ErrCacheError          = "EXT_CACHE_ERROR"
	ErrEmailServiceError   = "EXT_EMAIL_SERVICE_ERROR"
	ErrStorageError        = "EXT_STORAGE_ERROR"
	ErrStripeError         = "EXT_STRIPE_ERROR"
	ErrFirebaseError       = "EXT_FIREBASE_ERROR"
	ErrPaymentServiceError = "EXT_PAYMENT_SERVICE_ERROR"
)
