package services

import (
	"context"
	"encoding/json"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
	"path/filepath"
	"strings"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/email"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthService struct {
	accountRepo        repositories.AccountRepository
	subscriptionRepo   repositories.SubscriptionRepository
	contractRepo       repositories.TrainingContractRepository
	referralRepo       repositories.ReferralRepository
	currentUserService interfaces.CurrentUserService
	emailSender        email.Sender
	cacheClient        cache.Client
	uploadSvc          objectstorage.UploadService
	cleanupSvc         interfaces.AccountCleanupService
	logger             logging.UnifiedLogger
	emailConfirmation  confirmationSender
}

// confirmationSender sends a confirmation link to a known account.
type confirmationSender interface {
	SendFor(ctx context.Context, account *entities.Account) error
}

// WithEmailConfirmation lets forgot-password send a confirmation link instead
// of a reset link while the email is unconfirmed (#355).
func (as *AuthService) WithEmailConfirmation(sender confirmationSender) *AuthService {
	as.emailConfirmation = sender
	return as
}

func NewAuth(
	accountRepo repositories.AccountRepository,
	subscriptionRepo repositories.SubscriptionRepository,
	contractRepo repositories.TrainingContractRepository,
	referralRepo repositories.ReferralRepository,
	currentUserService interfaces.CurrentUserService,
	emailSender email.Sender,
	cacheClient cache.Client,
	logger logging.UnifiedLogger,
	uploadService objectstorage.UploadService,
	cleanupSvc interfaces.AccountCleanupService,
) interfaces.AccountService {
	return &AuthService{
		accountRepo:        accountRepo,
		subscriptionRepo:   subscriptionRepo,
		contractRepo:       contractRepo,
		referralRepo:       referralRepo,
		currentUserService: currentUserService,
		emailSender:        emailSender,
		cacheClient:        cacheClient,
		uploadSvc:          uploadService,
		cleanupSvc:         cleanupSvc,
		logger:             logger,
	}
}

type ResetToken struct {
	Token     string
	AccountId uuid.UUID
}

func (as *AuthService) Login(ctx context.Context, command *commands.LoginCommand) (*commands.LoginResult, error) {
	normalizedEmail := valueobjects.NormalizeEmail(command.Email)

	as.logger.InfoContext(ctx, "User login attempt",
		zap.String("email", normalizedEmail),
		zap.Bool("is_mobile", contextutils.IsMobile(ctx)))

	account, err := as.accountRepo.GetAccountByEmail(ctx, normalizedEmail)
	if err != nil {
		as.logger.WarnContext(ctx, "Login failed: account not found",
			zap.String("email", normalizedEmail))
		// Return generic invalid credentials error for security (don't reveal if email exists)
		return nil, apperrors.NewUnauthorizedError(
			apperrors.ErrInvalidCredentials,
			"invalid_credentials",
		)
	}

	if err := account.ValidatePassword(command.Password); err != nil {
		as.logger.WarnContext(ctx, "Login failed: invalid password",
			zap.String("email", normalizedEmail),
			zap.String("account_id", account.Id.String()))
		// Return generic invalid credentials error for security (don't reveal if email exists)
		return nil, apperrors.NewUnauthorizedError(
			apperrors.ErrInvalidCredentials,
			"invalid_credentials",
		)
	}

	// #355: an unconfirmed email no longer blocks login. The few actions that
	// need a confirmed address are guarded individually.
	result, err := newLoginResult(account)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to generate auth tokens",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return nil, err
	}

	as.logger.InfoContext(ctx, "User login successful",
		zap.String("account_id", account.Id.String()),
		zap.String("account_type", account.Type),
		zap.Bool("has_free_access", account.HasFreeAccess))

	// Record login as activity immediately so a just-logged-in user is not shown as
	// dormant until their first subsequent request. Best-effort: never fail login on it.
	if err := as.accountRepo.UpdateLastActiveAt(ctx, account.Id, time.Now().UTC()); err != nil {
		as.logger.WarnContext(ctx, "Failed to update last_active_at on login",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
	}

	return result, nil
}

// newLoginResult issues the auth/refresh token pair for an account. Shared by
// login and registration (which logs the new user in straight away, #355).
func newLoginResult(account *entities.Account) (*commands.LoginResult, error) {
	authToken, refreshToken, err := utils.GenerateAuthTokenPairs(account.Id, string(account.Email), account.Type, account.HasFreeAccess, account.CanViewInternalTrainers)
	if err != nil {
		return nil, err
	}
	return &commands.LoginResult{
		AuthToken:               authToken,
		AccountType:             account.Type,
		RefreshToken:            refreshToken,
		CanViewInternalTrainers: account.CanViewInternalTrainers,
		EmailConfirmed:          account.IsEmailConfirmed,
	}, nil
}

func (as *AuthService) RegisterFcmToken(ctx context.Context, command *commands.RegisterFcmTokenCommand) error {
	user, err := as.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	account, err := as.accountRepo.GetAccountById(ctx, user.Id)
	if err != nil {
		return err
	}

	account.SetFcmToken(command.FcmToken, command.DeviceLanguage)
	if err := as.accountRepo.Update(ctx, account); err != nil {
		return err
	}

	return nil
}

func (as *AuthService) UnregisterFcmToken(ctx context.Context) error {
	user, err := as.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	account, err := as.accountRepo.GetAccountById(ctx, user.Id)
	if err != nil {
		return err
	}

	account.ClearFcmToken()
	if err := as.accountRepo.Update(ctx, account); err != nil {
		return err
	}

	return nil
}

func (as *AuthService) ForgotPassword(ctx context.Context, command *commands.ForgotPasswordCommand) error {
	normalizedEmail := valueobjects.NormalizeEmail(command.Email)

	as.logger.InfoContext(ctx, "Password reset requested",
		zap.String("email", normalizedEmail))

	account, err := as.accountRepo.GetAccountByEmail(ctx, normalizedEmail)
	if err != nil || account == nil {
		// Don't log details for security - just return success to prevent email enumeration
		as.logger.InfoContext(ctx, "Password reset request completed (account not found)",
			zap.String("email", normalizedEmail))
		return nil
	}

	// #355: a reset link only goes to a confirmed address. For an unconfirmed
	// one we send the confirmation link instead: opening it proves the inbox,
	// after which the user can reset the password.
	if !account.IsEmailConfirmed && as.emailConfirmation != nil {
		if err := as.emailConfirmation.SendFor(ctx, account); err != nil {
			as.logger.ErrorContext(ctx, "Failed to send confirmation email for unconfirmed password reset",
				zap.String("account_id", account.Id.String()),
				zap.Error(err))
			return err
		}
		as.logger.InfoContext(ctx, "Password reset requested for unconfirmed email; confirmation sent instead",
			zap.String("account_id", account.Id.String()))
		return nil
	}

	token, err := utils.GenerateRandomHash()
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to generate reset token",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}

	tokenData := ResetToken{
		Token:     token,
		AccountId: account.Id,
	}

	tokenJson, err := json.Marshal(tokenData)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to marshal reset token",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}

	if err := as.cacheClient.Set(ctx, token, tokenJson, time.Minute*10); err != nil {
		as.logger.ErrorContext(ctx, "Failed to cache reset token",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}

	err = as.emailSender.SendResetPassword(ctx, string(account.Email), token)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to send reset password email",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}

	as.logger.InfoContext(ctx, "Password reset email sent successfully",
		zap.String("account_id", account.Id.String()))

	return nil
}

func (as *AuthService) ResetPassword(ctx context.Context, command *commands.ResetPasswordCommand) error {
	as.logger.InfoContext(ctx, "Password reset attempt")

	tokenFromCache, err := as.cacheClient.Get(ctx, command.ResetToken)
	if err != nil || tokenFromCache == "" {
		as.logger.WarnContext(ctx, "Invalid or expired reset token used",
			zap.String("token", command.ResetToken))
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_or_expired_reset_token", map[string]interface{}{"token": "invalid_or_expired"})
	}

	var resetToken ResetToken
	err = json.Unmarshal([]byte(tokenFromCache), &resetToken)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to unmarshal reset token",
			zap.Error(err))
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_reset_token", map[string]interface{}{"token": "malformed"})
	}

	// Immediately invalidate token after validation to prevent reuse
	if err := as.cacheClient.Remove(ctx, command.ResetToken); err != nil {
		as.logger.ErrorContext(ctx, "Failed to remove reset token from cache",
			zap.String("account_id", resetToken.AccountId.String()),
			zap.Error(err))
		return err
	}

	account, err := as.accountRepo.GetAccountById(ctx, resetToken.AccountId)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to get account for password reset",
			zap.String("account_id", resetToken.AccountId.String()),
			zap.Error(err))
		return err
	}

	if err := account.ChangePassword(command.NewPassword); err != nil {
		as.logger.ErrorContext(ctx, "Failed to change password",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}

	if err := as.accountRepo.Update(ctx, account); err != nil {
		as.logger.ErrorContext(ctx, "Failed to update account after password change",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return err
	}

	as.logger.InfoContext(ctx, "Password reset successful",
		zap.String("account_id", account.Id.String()))

	return nil
}

func (as *AuthService) ChangePassword(ctx context.Context, command *commands.UpdatePasswordCommand) error {
	user, err := as.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	as.logger.InfoContext(ctx, "Password change attempt",
		zap.String("account_id", user.Id.String()))

	account, err := as.accountRepo.GetAccountById(ctx, user.Id)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to get account for password change",
			zap.String("account_id", user.Id.String()),
			zap.Error(err))
		return err
	}

	if err := account.ValidatePassword(command.OldPassword); err != nil {
		as.logger.WarnContext(ctx, "Password change failed: invalid current password",
			zap.String("account_id", user.Id.String()))
		return TranslateError(ctx, err)
	}

	if err := account.ChangePassword(command.NewPassword); err != nil {
		as.logger.ErrorContext(ctx, "Failed to change password",
			zap.String("account_id", user.Id.String()),
			zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err := as.accountRepo.Update(ctx, account); err != nil {
		as.logger.ErrorContext(ctx, "Failed to update account after password change",
			zap.String("account_id", user.Id.String()),
			zap.Error(err))
		return err
	}

	as.logger.InfoContext(ctx, "Password change successful",
		zap.String("account_id", user.Id.String()))

	return nil
}

func (as *AuthService) RefreshToken(ctx context.Context, command *commands.RefreshTokenCommand) (string, error) {
	userClaims, err := utils.GetUserClaimsFromToken(command.RefreshToken)
	if err != nil {
		return "", err
	}

	account, err := as.accountRepo.GetAccountById(ctx, userClaims.AccountId)
	if err != nil {
		return "", err
	}

	if err := as.enforceTrainerAccess(ctx, account); err != nil {
		return "", err
	}

	authToken, err := utils.GenerateAuthToken(account.Id, string(account.Email), account.Type, account.HasFreeAccess, account.CanViewInternalTrainers)
	if err != nil {
		return "", err
	}

	return authToken, nil
}

func (as *AuthService) enforceTrainerAccess(ctx context.Context, account *entities.Account) error {
	if account.Type == entities.ClientAccount || account.HasFreeAccess {
		return nil
	}

	if active, ok := getCachedTrainerSubscriptionAccess(ctx, as.cacheClient, as.logger, account.Id); ok {
		if active {
			return nil
		}
		return apperrors.NewPaymentRequiredError(
			apperrors.ErrSubscriptionInactive,
			"subscription_required_or_expired",
		)
	}

	active, ttl, err := calculateTrainerSubscriptionAccess(ctx, as.subscriptionRepo, as.referralRepo, as.contractRepo, account.Id)
	if err != nil {
		as.logger.ErrorContext(ctx, "Failed to check trainer subscription access",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return apperrors.NewInternalError(
			apperrors.ErrDatabaseError,
			"subscription_service_temporarily_unavailable",
			err,
		)
	}

	cacheTrainerSubscriptionAccess(ctx, as.cacheClient, as.logger, account.Id, active, ttl)
	if !active {
		return apperrors.NewPaymentRequiredError(
			apperrors.ErrSubscriptionInactive,
			"subscription_required_or_expired",
		)
	}

	return nil
}

func (as *AuthService) UploadAsset(ctx context.Context, command *commands.UploadAssetCommand) (*dtos.AccountAssetDto, error) {
	user, err := as.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	filename := command.File.Filename
	ext := strings.ToLower(filepath.Ext(filename))

	asset, err := entities.NewAccountAsset(user.Id, "", command.Type, ext)
	if err != nil {
		return nil, TranslateError(ctx, err)
	}

	assetFromDb, err := as.accountRepo.GetAccountAssetByType(ctx, user.Id, command.Type)
	if err != nil {
		return nil, err
	}

	// Profile and cover images are singletons: re-uploading replaces the existing
	// one so a trainer never accumulates stale heroes.
	isSingletonAsset := asset.Type == valueobjects.AccountAssetTypeProfileImage ||
		asset.Type == valueobjects.AccountAssetTypeCoverImage
	if assetFromDb != nil && isSingletonAsset {
		if err := as.uploadSvc.DeleteFileByURL(ctx, assetFromDb.Url); err != nil {
			return nil, err
		}

		if err := as.accountRepo.DeleteAccountAssetById(ctx, assetFromDb.Id); err != nil {
			return nil, err
		}
	}

	url, err := as.uploadSvc.UploadFile(ctx, command.File, "accounts")
	if err != nil {
		return nil, err
	}

	asset.Url = url

	if err := as.accountRepo.CreateAccountAsset(ctx, asset); err != nil {
		return nil, err
	}

	return dtos.ToAccountAssetDto(asset), nil
}

func (as *AuthService) DeleteAsset(ctx context.Context, command *commands.DeleteAssetCommand) error {
	asset, err := as.accountRepo.GetAccountAssetById(ctx, command.AssetId)
	if err != nil {
		return err
	}

	if err := as.accountRepo.DeleteAccountAssetById(ctx, asset.Id); err != nil {
		return err
	}

	if err := as.uploadSvc.DeleteFileByURL(ctx, asset.Url); err != nil {
		return err
	}

	return nil
}

func (as *AuthService) DeleteAccount(ctx context.Context) error {
	user, err := as.currentUserService.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, as.logger, "Failed to get current user for account deletion", err)
		return err
	}

	as.logger.InfoContext(ctx, "Account deletion requested",
		zap.String("account_id", user.Id.String()),
		zap.String("account_type", user.Type))

	if err := as.cleanupSvc.CleanupAccount(ctx, user.Id, user.Type, user.Email); err != nil {
		as.logger.ErrorContext(ctx, "Account cleanup failed",
			zap.String("account_id", user.Id.String()),
			zap.Error(err))
		return err
	}

	as.logger.InfoContext(ctx, "Account deleted successfully",
		zap.String("account_id", user.Id.String()))

	return nil
}
