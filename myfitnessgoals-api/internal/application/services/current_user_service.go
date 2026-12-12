package services

import (
	"context"
	stderrors "errors"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

var internalTrainerAccessOverrides sync.Map // map[uuid.UUID]bool

func setInternalTrainerAccessOverride(accountID uuid.UUID, canView bool) {
	internalTrainerAccessOverrides.Store(accountID, canView)
}

type CurrentUserService struct {
	accountRepo repositories.AccountRepository
	trainerRepo repositories.TrainerRepository
	clientRepo  repositories.ClientRepository
}

func NewCurrentUser(
	accountRepo repositories.AccountRepository,
	trainerRepo repositories.TrainerRepository,
	clientRepo repositories.ClientRepository,
) interfaces.CurrentUserService {
	return &CurrentUserService{
		accountRepo: accountRepo,
		trainerRepo: trainerRepo,
		clientRepo:  clientRepo,
	}
}

func (s *CurrentUserService) Get(ctx context.Context) (*shared.CurrentUser, error) {
	authToken, ok := contextutils.GetAuthToken(ctx)
	if !ok {
		return nil, errors.NewUnauthorizedError(errors.ErrTokenInvalid, "session_invalid")
	}

	claims, err := utils.GetUserClaimsFromToken(authToken)
	if err != nil {
		return nil, errors.NewUnauthorizedError(errors.ErrTokenInvalid, "session_invalid")
	}

	currentUser := &shared.CurrentUser{
		Id:                      claims.AccountId,
		Type:                    claims.Type,
		Email:                   claims.Email,
		HasFreeAccess:           claims.HasFreeAccess,
		CanViewInternalTrainers: s.canViewInternalTrainers(ctx, claims.AccountId, claims.CanViewInternalTrainers),
	}
	return currentUser, nil
}

func (s *CurrentUserService) canViewInternalTrainers(ctx context.Context, accountID uuid.UUID, claimValue bool) bool {
	if canViewInternal, ok := internalTrainerAccessOverrides.Load(accountID); ok {
		return canViewInternal.(bool)
	}
	if claimValue {
		return true
	}
	if s.accountRepo == nil {
		return false
	}

	account, err := s.accountRepo.GetAccountById(ctx, accountID)
	if err != nil || account == nil {
		return false
	}
	internalTrainerAccessOverrides.Store(accountID, account.CanViewInternalTrainers)
	return account.CanViewInternalTrainers
}

func (s *CurrentUserService) GetCurrentTrainer(ctx context.Context) (*entities.Trainer, error) {
	authToken, ok := contextutils.GetAuthToken(ctx)
	if !ok {
		return nil, errors.NewUnauthorizedError(errors.ErrTokenInvalid, "session_invalid")
	}

	claims, err := utils.GetUserClaimsFromToken(authToken)
	if err != nil {
		return nil, err
	}

	if claims.Type != entities.TrainerAccount {
		return nil, errors.NewForbiddenError(errors.ErrTrainerOnlyAction, "trainer_only_action")
	}

	trainer, err := s.trainerRepo.GetByTrainerId(ctx, claims.AccountId)
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewUnauthorizedError(errors.ErrTokenInvalid, "session_invalid")
		}
		return nil, err
	}

	return trainer, nil
}

func (s *CurrentUserService) GetCurrentClient(ctx context.Context) (*entities.Client, error) {
	authToken, ok := contextutils.GetAuthToken(ctx)
	if !ok {
		return nil, errors.NewUnauthorizedError(errors.ErrTokenInvalid, "session_invalid")
	}

	claims, err := utils.GetUserClaimsFromToken(authToken)
	if err != nil {
		return nil, err
	}

	if claims.Type != entities.ClientAccount {
		return nil, errors.NewForbiddenError(errors.ErrClientOnlyAction, "client_only_action")
	}

	client, err := s.clientRepo.GetClientById(ctx, claims.AccountId)
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NewUnauthorizedError(errors.ErrTokenInvalid, "session_invalid")
		}
		return nil, err
	}

	return client, nil
}
