package services

import (
	"context"
	stderrors "errors"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// inviteCreateAttempts bounds retries when a new random code clashes.
const inviteCreateAttempts = 5

// inviteSuggestionLookups bounds how many alternatives are checked when a
// personal code is taken.
const inviteSuggestionLookups = 20

// Narrow dependencies keep the service easy to test.
type inviteTrainerReader interface {
	GetByTrainerId(ctx context.Context, id uuid.UUID) (*entities.Trainer, error)
}

type inviteContractStore interface {
	ExistsByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error)
	Create(ctx context.Context, contract *entities.TrainingContract) error
}

type inviteProfileReader interface {
	GetByTrainerId(ctx context.Context, trainerId uuid.UUID) (*entities.TrainerProfile, error)
}

type inviteSubscriptionCache interface {
	InvalidateSubscriptionCache(ctx context.Context, trainerID uuid.UUID)
}

// TrainerInviteService gives every trainer a personal invite code (#356). A
// client who signs up with it, or opens the link while logged in, gets a
// pending contract with the trainer to accept.
type TrainerInviteService struct {
	invites       repositories.TrainerInviteRepository
	trainers      inviteTrainerReader
	contracts     inviteContractStore
	profiles      inviteProfileReader
	current       interfaces.CurrentUserService
	notifications interfaces.NotificationService
	dashboard     interfaces.DashboardCache
	subscriptions inviteSubscriptionCache
	frontendURL   string
	logger        logging.UnifiedLogger
	now           func() time.Time
}

func NewTrainerInviteService(
	invites repositories.TrainerInviteRepository,
	trainers inviteTrainerReader,
	contracts inviteContractStore,
	profiles inviteProfileReader,
	current interfaces.CurrentUserService,
	notifications interfaces.NotificationService,
	dashboard interfaces.DashboardCache,
	subscriptions inviteSubscriptionCache,
	frontendURL string,
	logger logging.UnifiedLogger,
) *TrainerInviteService {
	return &TrainerInviteService{
		invites:       invites,
		trainers:      trainers,
		contracts:     contracts,
		profiles:      profiles,
		current:       current,
		notifications: notifications,
		dashboard:     dashboard,
		subscriptions: subscriptions,
		frontendURL:   strings.TrimRight(frontendURL, "/"),
		logger:        logger,
		now:           func() time.Time { return time.Now().UTC() },
	}
}

func (s *TrainerInviteService) GetMine(ctx context.Context) (*dtos.TrainerInviteDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}
	invite, err := s.ensureInvite(ctx, trainer.Id)
	if err != nil {
		return nil, err
	}
	return s.toDto(ctx, invite)
}

func (s *TrainerInviteService) UpdateMine(ctx context.Context, update dtos.UpdateTrainerInviteDto) (*dtos.TrainerInviteDto, error) {
	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}
	invite, err := s.ensureInvite(ctx, trainer.Id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	// Validate everything before saving anything.
	if update.ContractMonths != nil {
		if err := invite.SetContractMonths(*update.ContractMonths, now); err != nil {
			return nil, err
		}
	}
	if update.Code != nil {
		previous, err := invite.SetCode(*update.Code, now)
		if err != nil {
			return nil, err
		}
		if invite.Code != previous {
			if err := s.changeCode(ctx, invite, previous); err != nil {
				return nil, err
			}
		}
	}
	if update.ContractMonths != nil {
		if err := s.invites.Update(ctx, invite); err != nil {
			return nil, err
		}
	}
	return s.toDto(ctx, invite)
}

// changeCode saves a personal code (#371) unless another trainer already uses
// it, now or as a previous code. The old code keeps working.
func (s *TrainerInviteService) changeCode(ctx context.Context, invite *entities.TrainerInvite, previous string) error {
	owner, err := s.invites.GetByCode(ctx, invite.Code)
	if err != nil {
		return err
	}
	if owner != nil && owner.TrainerId != invite.TrainerId {
		return s.codeTaken(ctx, invite.Code)
	}
	err = s.invites.ChangeCode(ctx, invite, previous)
	if stderrors.Is(err, repositories.ErrInviteCodeTaken) || isUniqueViolation(err) {
		return s.codeTaken(ctx, invite.Code)
	}
	if err != nil {
		return err
	}
	s.logger.InfoContext(ctx, "Trainer changed invite code", zap.String("trainer_id", invite.TrainerId.String()))
	return nil
}

// codeTaken returns a 409 with a free alternative in fields.suggestion when
// one is found quickly.
func (s *TrainerInviteService) codeTaken(ctx context.Context, code string) error {
	appErr := errors.NewConflictError(errors.ErrInviteCodeTaken, "invite_code_taken")
	for i, candidate := range entities.InviteCodeSuggestions(code) {
		if i >= inviteSuggestionLookups {
			break
		}
		owner, err := s.invites.GetByCode(ctx, candidate)
		if err != nil {
			break
		}
		if owner == nil {
			return appErr.WithFields(map[string]interface{}{"field": "code", "suggestion": candidate})
		}
	}
	return appErr.WithFields(map[string]interface{}{"field": "code"})
}

func (s *TrainerInviteService) Lookup(ctx context.Context, code string) (*dtos.InvitePublicDto, error) {
	invite, trainer, err := s.resolve(ctx, code)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, inviteNotFound()
	}

	result := &dtos.InvitePublicDto{
		Code:           invite.Code,
		TrainerId:      trainer.Id,
		FirstName:      trainer.FirstName,
		LastName:       trainer.LastName,
		ContractMonths: invite.ContractMonths,
	}
	if profile, err := s.profiles.GetByTrainerId(ctx, trainer.Id); err == nil && profile != nil && profile.IsPublished {
		slug := profile.Slug
		result.PortfolioSlug = &slug
	}
	return result, nil
}

func (s *TrainerInviteService) Join(ctx context.Context, code string) (*dtos.JoinInviteResultDto, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}
	if user.Type != entities.ClientAccount {
		return nil, errors.NewForbiddenError(errors.ErrUnauthorizedContractAccess, "invite_only_for_clients")
	}

	invite, trainer, err := s.resolve(ctx, code)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, inviteNotFound()
	}

	client, err := s.current.GetCurrentClient(ctx)
	if err != nil {
		return nil, err
	}
	contract, err := s.connect(ctx, invite, trainer, client.Id, client.FirstName+" "+client.LastName, entities.InviteSourceLink)
	if err != nil {
		return nil, err
	}
	return &dtos.JoinInviteResultDto{ContractId: contract.Id, TrainerId: trainer.Id}, nil
}

// ConnectNewClient is called right after registration. Any problem is logged
// and ignored: the client is registered either way.
func (s *TrainerInviteService) ConnectNewClient(ctx context.Context, code string, client *entities.Client) {
	if strings.TrimSpace(code) == "" || client == nil {
		return
	}
	invite, trainer, err := s.resolve(ctx, code)
	if err != nil {
		s.logger.WarnContext(ctx, "Invite lookup failed during registration",
			zap.String("client_id", client.Id.String()), zap.Error(err))
		return
	}
	if invite == nil {
		s.logger.InfoContext(ctx, "Registration with unknown invite code",
			zap.String("client_id", client.Id.String()))
		return
	}
	if _, err := s.connect(ctx, invite, trainer, client.Id, client.FirstName+" "+client.LastName, entities.InviteSourceRegistration); err != nil {
		s.logger.WarnContext(ctx, "Failed to connect invited client",
			zap.String("client_id", client.Id.String()),
			zap.String("trainer_id", trainer.Id.String()),
			zap.Error(err))
	}
}

// resolve finds the invite and its (still existing) trainer. It returns nil,
// nil, nil when the code is malformed, unknown or the trainer is gone.
func (s *TrainerInviteService) resolve(ctx context.Context, rawCode string) (*entities.TrainerInvite, *entities.Trainer, error) {
	code, ok := entities.NormalizeInviteCode(rawCode)
	if !ok {
		return nil, nil, nil
	}
	invite, err := s.invites.GetByCode(ctx, code)
	if err != nil || invite == nil {
		return nil, nil, err
	}
	trainer, err := s.trainers.GetByTrainerId(ctx, invite.TrainerId)
	if err != nil {
		var appErr *errors.AppError
		if stderrors.As(err, &appErr) && appErr.Type == errors.NotFoundError {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	if trainer.DeletedAt != nil || (trainer.Account != nil && trainer.Account.DeletedAt != nil) {
		return nil, nil, nil
	}
	return invite, trainer, nil
}

// connect creates the pending contract (offered by the trainer, so the client
// accepts it), records the signup and notifies both sides.
func (s *TrainerInviteService) connect(
	ctx context.Context,
	invite *entities.TrainerInvite,
	trainer *entities.Trainer,
	clientId uuid.UUID,
	clientName, source string,
) (*entities.TrainingContract, error) {
	exists, err := s.contracts.ExistsByClientAndTrainer(ctx, clientId, trainer.Id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.NewConflictError(errors.ErrContractAlreadyExists, "contract_already_exists")
	}

	now := s.now()
	start, end := invite.ContractDates(now)
	contract, err := entities.NewTrainingContract(start, end, trainer.Id, clientId, entities.InitiatedByTrainer)
	if err != nil {
		return nil, err
	}
	if err := s.contracts.Create(ctx, contract); err != nil {
		return nil, err
	}

	// Reporting only: a failure here must not undo the connection.
	if err := s.invites.CreateSignup(ctx, entities.NewTrainerInviteSignup(invite, clientId, contract.Id, source, now)); err != nil {
		s.logger.WarnContext(ctx, "Failed to record invite signup", zap.Error(err))
	}

	s.dashboard.InvalidateForTrainer(ctx, trainer.Id)
	if s.subscriptions != nil {
		s.subscriptions.InvalidateSubscriptionCache(ctx, trainer.Id)
	}

	if err := s.notifications.SilentSync(ctx, uuid.UUIDs{clientId}, SyncTrainingContracts, SyncTrainers); err != nil {
		s.logger.WarnContext(ctx, "Failed to sync invited client", zap.Error(err))
	}
	contractId := contract.Id
	if _, err := s.notifications.PushMessage(ctx, &interfaces.PushMessage{
		AccountIds:  uuid.UUIDs{trainer.Id},
		TitleKey:    localization.KeyInviteClientJoinedTitle,
		BodyKey:     localization.KeyInviteClientJoinedBody,
		BodyArgs:    []interface{}{strings.TrimSpace(clientName)},
		Action:      ActionOpenTrainingContract,
		Id:          &contractId,
		SyncTargets: []string{SyncTrainingContracts, SyncClients},
	}); err != nil {
		s.logger.WarnContext(ctx, "Failed to notify trainer about invited client", zap.Error(err))
	}

	s.logger.InfoContext(ctx, "Client joined through trainer invite",
		zap.String("trainer_id", trainer.Id.String()),
		zap.String("client_id", clientId.String()),
		zap.String("contract_id", contract.Id.String()),
		zap.String("source", source))
	return contract, nil
}

// ensureInvite returns the trainer's invite, creating it with a fresh code on
// first use. Code clashes and concurrent creates are retried.
func (s *TrainerInviteService) ensureInvite(ctx context.Context, trainerId uuid.UUID) (*entities.TrainerInvite, error) {
	for range inviteCreateAttempts {
		invite, err := s.invites.GetByTrainerId(ctx, trainerId)
		if err != nil || invite != nil {
			return invite, err
		}
		invite, err = entities.NewTrainerInvite(trainerId, s.now())
		if err != nil {
			return nil, err
		}
		err = s.invites.Create(ctx, invite)
		if err == nil {
			return invite, nil
		}
		if !isUniqueViolation(err) {
			return nil, err
		}
		// Either the code was taken or another request created the invite;
		// the next round re-reads and, if needed, tries a new code.
	}
	s.logger.ErrorContext(ctx, "Could not create a unique invite code", zap.String("trainer_id", trainerId.String()))
	return nil, errors.NewInternalError(errors.ErrDatabaseError, "invite_code_generation_failed", nil)
}

func (s *TrainerInviteService) toDto(ctx context.Context, invite *entities.TrainerInvite) (*dtos.TrainerInviteDto, error) {
	joined, err := s.invites.CountSignups(ctx, invite.TrainerId)
	if err != nil {
		return nil, err
	}
	return &dtos.TrainerInviteDto{
		Code:           invite.Code,
		Link:           s.frontendURL + "/join/" + invite.Code,
		ContractMonths: invite.ContractMonths,
		JoinedCount:    joined,
	}, nil
}

func inviteNotFound() error {
	return errors.NewNotFoundError(errors.ErrTrainerNotFound, "invite_code_not_found")
}
