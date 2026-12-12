package services

import (
	"context"
	stderrors "errors"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TrainingContractService struct {
	contractRepo        repositories.TrainingContractRepository
	trainerRepo         repositories.TrainerRepository
	clientRepo          repositories.ClientRepository
	currentUserService  interfaces.CurrentUserService
	notificationService interfaces.NotificationService
	dashboardCache      interfaces.DashboardCache
	subscriptionService interfaces.SubscriptionService
	logger              logging.UnifiedLogger
}

func NewTrainingContract(
	contractRepo repositories.TrainingContractRepository,
	trainerRepo repositories.TrainerRepository,
	clientRepo repositories.ClientRepository,
	currentUserService interfaces.CurrentUserService,
	notificationService interfaces.NotificationService,
	dashboardCache interfaces.DashboardCache,
	subscriptionService interfaces.SubscriptionService,
	logger logging.UnifiedLogger,
) interfaces.TrainingContractService {

	return &TrainingContractService{
		contractRepo:        contractRepo,
		trainerRepo:         trainerRepo,
		clientRepo:          clientRepo,
		currentUserService:  currentUserService,
		notificationService: notificationService,
		dashboardCache:      dashboardCache,
		subscriptionService: subscriptionService,
		logger:              logger,
	}
}

func (s *TrainingContractService) New(ctx context.Context,
	command *commands.NewTrainingContractCommand) error {

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	var trainerId, clientId uuid.UUID
	var targetUserId uuid.UUID
	var initiatedBy string

	switch currentUser.Type {
	case entities.ClientAccount:
		trainerId = command.TrainerId
		clientId = currentUser.Id
		targetUserId = trainerId
		initiatedBy = entities.InitiatedByClient

		trainerExists, err := s.trainerRepo.Exists(ctx, trainerId)
		if err != nil {
			return err
		}
		if !trainerExists {
			return errors.NewNotFoundError(errors.ErrTrainerNotFound, "trainer_not_found")
		}
	case entities.TrainerAccount:
		trainerId = currentUser.Id
		clientId = command.ClientId
		targetUserId = clientId
		initiatedBy = entities.InitiatedByTrainer

		clientExists, err := s.clientRepo.Exists(ctx, clientId)
		if err != nil {
			return err
		}
		if !clientExists {
			return errors.NewNotFoundError(errors.ErrClientNotFound, "client_account_not_found")
		}
	default:
		return errors.NewForbiddenError(errors.ErrUnauthorizedContractAccess, "only_clients_and_trainers_can_initiate_contracts")
	}

	exists, err := s.contractRepo.ExistsByClientAndTrainer(ctx, clientId, trainerId)
	if err != nil {
		return err
	}
	if exists {
		return errors.NewConflictError(errors.ErrContractAlreadyExists, "contract_already_exists")
	}

	trainingContract, err := entities.NewTrainingContract(command.StartDate, command.EndDate, trainerId, clientId, initiatedBy)
	if err != nil {
		return err
	}

	if err := s.contractRepo.Create(ctx, trainingContract); err != nil {
		return err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, trainerId)
	s.invalidateSubscriptionCache(ctx, trainerId)

	// Notification routing:
	// - SilentSync to initiator
	// - PushSync to receiver

	if err := s.notificationService.SilentSync(ctx, []uuid.UUID{currentUser.Id}, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification to initiator",
			zap.Error(err),
			zap.String("initiator_id", currentUser.Id.String()))
	}

	if err := s.notificationService.PushSync(
		ctx,
		[]uuid.UUID{targetUserId},
		localization.KeyTrainingContractRequestedTitle,
		localization.KeyTrainingContractRequestedBody,
		SyncTrainingContracts,
		SyncClients,
	); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send push notification to target user",
			zap.Error(err),
			zap.String("target_id", targetUserId.String()),
			zap.String("contract_id", trainingContract.Id.String()))
	}

	return nil
}

func (s *TrainingContractService) Accept(ctx context.Context, command *commands.AcceptTrainingContractCommand) error {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	contract, err := s.contractRepo.GetById(ctx, command.TrainingContractId)
	if err != nil {
		return err
	}

	if err := contract.ValidateCanAccept(user.Id, user.Type); err != nil {
		return err
	}

	// Only enforce the trainer's plan limit when the trainer is the acceptor
	// (client-initiated request). For trainer-initiated requests the trainer
	// already committed by sending; surfacing this error to the client would
	// leak the trainer's subscription state and trigger an action-required UI
	// the client cannot resolve.
	//
	// A renewal that continues a still-active contract never adds a client and
	// is exempt. One whose contract already ended counts as a new client.
	previous, err := s.loadRenewedContract(ctx, contract)
	if err != nil {
		return err
	}
	continuesActive := previous != nil && previous.ContractStatus == valueobjects.Active

	if user.Type == entities.TrainerAccount && !continuesActive {
		if err := s.enforceTrainerClientLimit(ctx, contract.TrainerId); err != nil {
			return err
		}
	}

	switch {
	case continuesActive && time.Time(contract.StartDate).After(utcDate(time.Now())):
		// The current term is still running: the renewal waits as scheduled
		// and the expiration job hands over on the current end date (#392).
		if err := contract.AcceptRenewal(user.Id, user.Type); err != nil {
			return err
		}
		err = s.contractRepo.Update(ctx, contract)
	case continuesActive:
		// The current term has already reached its end date: take over now and
		// close it in the same transaction, so the pair keeps one active contract.
		if err := contract.Accept(user.Id, user.Type); err != nil {
			return err
		}
		previous.CompleteForRenewal()
		err = s.contractRepo.UpdateAll(ctx, previous, contract)
	default:
		if err := contract.Accept(user.Id, user.Type); err != nil {
			return err
		}
		err = s.contractRepo.Update(ctx, contract)
	}
	if err != nil {
		return err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)
	s.invalidateSubscriptionCache(ctx, contract.TrainerId)

	// SilentSync to the party performing the action
	if err := s.notificationService.SilentSync(ctx, []uuid.UUID{user.Id}, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification to actor",
			zap.Error(err),
			zap.String("user_id", user.Id.String()))
	}

	// Determine the other party to receive push notification
	notificationReceiverId := contract.TrainerId
	if user.Id == contract.TrainerId {
		notificationReceiverId = contract.ClientId
	}

	if err := s.notificationService.PushSync(ctx, []uuid.UUID{notificationReceiverId}, localization.KeyTrainingContractAcceptedTitle, localization.KeyTrainingContractAcceptedBody, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send push notification to other party",
			zap.Error(err),
			zap.String("receiver_id", notificationReceiverId.String()),
			zap.String("contract_id", contract.Id.String()))
	}

	return nil
}

func (s *TrainingContractService) Cancel(ctx context.Context, command *commands.CancelTrainingContractCommand) error {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	contract, err := s.contractRepo.GetById(ctx, command.TrainingContractId)
	if err != nil {
		return err
	}

	isRenewalCancel := contract.ContractStatus == valueobjects.Scheduled

	if err := contract.Cancel(user.Id, user.Type); err != nil {
		return err
	}

	// Ending a contract also calls off its scheduled renewal: the relationship
	// is over, so the renewal must not start later. A pending renewal is left
	// alone; accepting it is refused once the contract it continues is cancelled.
	var renewal *entities.TrainingContract
	if !isRenewalCancel {
		open, err := s.contractRepo.GetOpenRenewal(ctx, contract.Id)
		if err != nil {
			return err
		}
		if open != nil && open.ContractStatus == valueobjects.Scheduled {
			if err := open.Cancel(user.Id, user.Type); err != nil {
				return err
			}
			renewal = open
		}
	}

	if renewal != nil {
		err = s.contractRepo.UpdateAll(ctx, contract, renewal)
	} else {
		err = s.contractRepo.Update(ctx, contract)
	}
	if err != nil {
		return err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)
	s.invalidateSubscriptionCache(ctx, contract.TrainerId)

	if isRenewalCancel {
		s.notifyRenewalCancelled(ctx, contract, user.Id)
		return nil
	}

	// Sync both parties immediately to ensure real-time status updates
	// This prevents the "logic deadlock" where trainer sees "Active" but contract is already cancelled
	if err := s.notificationService.SilentSync(ctx, []uuid.UUID{contract.ClientId, contract.TrainerId}, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification for contract cancellation",
			zap.Error(err),
			zap.String("client_id", contract.ClientId.String()),
			zap.String("trainer_id", contract.TrainerId.String()))
	}

	// Determine the other party to receive push notification
	notificationReceiverId := contract.TrainerId
	if user.Id == contract.TrainerId {
		notificationReceiverId = contract.ClientId
	}

	if err := s.notificationService.PushSync(ctx, []uuid.UUID{notificationReceiverId}, localization.KeyTrainingContractCancelledTitle, localization.KeyTrainingContractCancelledBody, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send push notification for cancelled contract",
			zap.Error(err),
			zap.String("receiver_id", notificationReceiverId.String()),
			zap.String("contract_id", contract.Id.String()))
	}

	return nil
}

func (s *TrainingContractService) Reject(ctx context.Context, command *commands.RejectTrainingContractCommand) error {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	contract, err := s.contractRepo.GetById(ctx, command.TrainingContractId)
	if err != nil {
		return err
	}

	if err := contract.Reject(user.Id, user.Type); err != nil {
		return err
	}

	if err := s.contractRepo.Update(ctx, contract); err != nil {
		return err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)
	s.invalidateSubscriptionCache(ctx, contract.TrainerId)

	// SilentSync to the party performing the action
	if err := s.notificationService.SilentSync(ctx, []uuid.UUID{user.Id}, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification to actor",
			zap.Error(err),
			zap.String("user_id", user.Id.String()))
	}

	// Determine the other party to receive push notification
	notificationReceiverId := contract.TrainerId
	if user.Id == contract.TrainerId {
		notificationReceiverId = contract.ClientId
	}

	if err := s.notificationService.PushSync(ctx, []uuid.UUID{notificationReceiverId}, localization.KeyTrainingContractRejectedTitle, localization.KeyTrainingContractRejectedBody, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send push notification to other party",
			zap.Error(err),
			zap.String("receiver_id", notificationReceiverId.String()),
			zap.String("contract_id", contract.Id.String()))
	}

	return nil
}

func (s *TrainingContractService) Withdraw(ctx context.Context, command *commands.WithdrawTrainingContractCommand) error {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	contract, err := s.contractRepo.GetById(ctx, command.TrainingContractId)
	if err != nil {
		return err
	}

	if err := contract.Withdraw(user.Id, user.Type); err != nil {
		return err
	}

	if err := s.contractRepo.Update(ctx, contract); err != nil {
		return err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)
	s.invalidateSubscriptionCache(ctx, contract.TrainerId)

	if err := s.notificationService.SilentSync(ctx, []uuid.UUID{user.Id}, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification to actor",
			zap.Error(err),
			zap.String("user_id", user.Id.String()))
	}

	// Mirror New(): the recipient's pending list (and a trainer's client list) loses this request.
	recipientId := contract.RecipientId()
	if err := s.notificationService.PushSync(
		ctx,
		[]uuid.UUID{recipientId},
		localization.KeyTrainingContractWithdrawnTitle,
		localization.KeyTrainingContractWithdrawnBody,
		SyncTrainingContracts,
		SyncClients,
	); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send push notification for withdrawn contract request",
			zap.Error(err),
			zap.String("receiver_id", recipientId.String()),
			zap.String("contract_id", contract.Id.String()))
	}

	return nil
}

func (s *TrainingContractService) GetPaginated(ctx context.Context, page, pageSize int, search, status string) (dtos.PaginatedResponse[dtos.TrainingContractDto], error) {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return dtos.PaginatedResponse[dtos.TrainingContractDto]{}, err
	}

	contracts, totalItems, err := s.contractRepo.GetPaginated(ctx, user.Id, user.Type, page, pageSize, search, status)
	if err != nil {
		return dtos.PaginatedResponse[dtos.TrainingContractDto]{}, err
	}

	contractDtos := dtos.ToTrainingContractDTOsWithUserType(contracts, user.Type)

	// Attach each running contract's pending or scheduled renewal, so the list
	// can show it even when the renewal row is on another page or filter.
	activeIds := make([]uuid.UUID, 0, len(contracts))
	for i := range contracts {
		if contracts[i].ContractStatus == valueobjects.Active {
			activeIds = append(activeIds, contracts[i].Id)
		}
	}
	renewals, err := s.contractRepo.GetOpenRenewals(ctx, activeIds)
	if err != nil {
		return dtos.PaginatedResponse[dtos.TrainingContractDto]{}, err
	}
	for i := range contractDtos {
		if renewal, ok := renewals[contractDtos[i].Id]; ok {
			contractDtos[i].Renewal = dtos.ToTrainingContractRenewalDto(&renewal)
		}
	}

	response := dtos.NewPaginatedResponse(contractDtos, page, pageSize, totalItems)

	return response, nil
}

func (s *TrainingContractService) invalidateSubscriptionCache(ctx context.Context, trainerID uuid.UUID) {
	if s.subscriptionService != nil {
		s.subscriptionService.InvalidateSubscriptionCache(ctx, trainerID)
	}
}

// enforceTrainerClientLimit returns ErrClientLimitReached when the trainer
// would exceed their plan's active client limit. Trainers with free access
// granted by an admin are exempt from plan limits.
func (s *TrainingContractService) enforceTrainerClientLimit(ctx context.Context, trainerID uuid.UUID) error {
	trainer, err := s.trainerRepo.GetByTrainerId(ctx, trainerID)
	if err != nil {
		return err
	}
	if trainer != nil && trainer.Account != nil && trainer.Account.HasFreeAccess {
		return nil
	}

	plan, err := s.subscriptionService.GetPlanForTrainer(ctx, trainerID)
	if err != nil {
		return err
	}
	limit := valueobjects.MaxClients(plan)
	activeCount, err := s.contractRepo.CountActiveByTrainerID(ctx, trainerID)
	if err != nil {
		return err
	}
	if activeCount >= limit {
		return errors.NewConflictError(
			errors.ErrClientLimitReached,
			"client_limit_reached",
		).WithFields(map[string]interface{}{
			"current_count": activeCount,
			"max_allowed":   limit,
			"plan":          plan,
		})
	}
	return nil
}

// loadRenewedContract returns the contract a renewal continues, nil for a
// normal contract or when the renewed contract no longer exists. Accepting a
// renewal of a contract that was cancelled is refused: one side ended the
// relationship, so the renewal must not bring it back.
func (s *TrainingContractService) loadRenewedContract(ctx context.Context, contract *entities.TrainingContract) (*entities.TrainingContract, error) {
	if !contract.IsRenewal() {
		return nil, nil
	}

	previous, err := s.contractRepo.GetById(ctx, *contract.RenewedFromId)
	if err != nil {
		var appErr *errors.AppError
		if stderrors.As(err, &appErr) && appErr.Type == errors.NotFoundError {
			return nil, nil
		}
		return nil, err
	}

	if previous.ContractStatus == valueobjects.Cancelled {
		return nil, errors.NewValidationError(
			errors.ErrInvalidContractState,
			"contract_renewal_previous_cancelled",
			map[string]interface{}{"renewed_from_id": previous.Id.String()},
		)
	}
	return previous, nil
}

// Renew lets either party of an active contract ask to continue it. The
// request is a new pending contract starting at the current end date; the
// other party accepts or rejects it through the usual endpoints.
func (s *TrainingContractService) Renew(ctx context.Context, command *commands.RenewTrainingContractCommand) (*dtos.TrainingContractDto, error) {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	contract, err := s.contractRepo.GetById(ctx, command.TrainingContractId)
	if err != nil {
		return nil, err
	}

	renewal, err := contract.NewRenewal(user.Id, user.Type, command.EndDate)
	if err != nil {
		return nil, err
	}

	open, err := s.contractRepo.GetOpenRenewal(ctx, contract.Id)
	if err != nil {
		return nil, err
	}
	if open != nil {
		return nil, openRenewalConflict(open, "contract_renewal_already_pending", "contract_renewal_already_scheduled")
	}

	if err := s.contractRepo.Create(ctx, renewal); err != nil {
		// A unique index allows one open renewal per contract; a request
		// racing another one loses here and gets the same conflict.
		if openNow, checkErr := s.contractRepo.GetOpenRenewal(ctx, contract.Id); checkErr == nil && openNow != nil {
			return nil, openRenewalConflict(openNow, "contract_renewal_already_pending", "contract_renewal_already_scheduled")
		}
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)

	if err := s.notificationService.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncTrainingContracts); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification to renewal initiator",
			zap.Error(err),
			zap.String("initiator_id", user.Id.String()))
	}

	// The recipient also gets a silent sync: app versions that don't know the
	// open_training_contract action ignore the visible push's syncTargets, and
	// the new pending renewal must still reach them.
	recipientId := renewal.RecipientId()
	if err := s.notificationService.SilentSync(ctx, uuid.UUIDs{recipientId}, SyncTrainingContracts, SyncClients); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification to renewal recipient",
			zap.Error(err),
			zap.String("recipient_id", recipientId.String()))
	}

	renewalId := renewal.Id
	if _, err := s.notificationService.PushMessage(ctx, &interfaces.PushMessage{
		AccountIds:  uuid.UUIDs{recipientId},
		TitleKey:    localization.KeyTrainingContractRenewalRequestedTitle,
		BodyKey:     localization.KeyTrainingContractRenewalRequestedBody,
		BodyArgs:    []interface{}{otherPartyName(contract, recipientId)},
		Action:      ActionOpenTrainingContract,
		Id:          &renewalId,
		SyncTargets: []string{SyncTrainingContracts, SyncClients},
	}); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send renewal request push",
			zap.Error(err),
			zap.String("recipient_id", recipientId.String()),
			zap.String("contract_id", renewal.Id.String()))
	}

	s.logger.InfoContext(ctx, "Training contract renewal requested",
		zap.String("contract_id", contract.Id.String()),
		zap.String("renewal_id", renewal.Id.String()))

	dto := dtos.ToTrainingContractDto(renewal, user.Type)
	return &dto, nil
}

// ChangeEndDate lets the trainer extend, shorten or remove the end of an
// active contract without a renewal request. Refused while a renewal is
// pending or scheduled: it starts at the current end date.
func (s *TrainingContractService) ChangeEndDate(ctx context.Context, command *commands.ChangeTrainingContractEndDateCommand) (*dtos.TrainingContractDto, error) {
	user, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	contract, err := s.contractRepo.GetById(ctx, command.TrainingContractId)
	if err != nil {
		return nil, err
	}

	if err := contract.ChangeEndDate(user.Id, user.Type, command.EndDate); err != nil {
		return nil, err
	}

	open, err := s.contractRepo.GetOpenRenewal(ctx, contract.Id)
	if err != nil {
		return nil, err
	}
	if open != nil {
		return nil, openRenewalConflict(open, "contract_end_date_change_renewal_pending", "contract_end_date_change_renewal_scheduled")
	}

	if err := s.contractRepo.Update(ctx, contract); err != nil {
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)

	if err := s.notificationService.SilentSync(ctx, uuid.UUIDs{contract.TrainerId, contract.ClientId}, SyncTrainingContracts, SyncClients); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification for contract end date change",
			zap.Error(err),
			zap.String("contract_id", contract.Id.String()))
	}

	contractId := contract.Id
	msg := &interfaces.PushMessage{
		AccountIds:  uuid.UUIDs{contract.ClientId},
		TitleKey:    localization.KeyTrainingContractEndDateChangedTitle,
		Action:      ActionOpenTrainingContract,
		Id:          &contractId,
		SyncTargets: []string{SyncTrainingContracts},
	}
	trainerName := otherPartyName(contract, contract.ClientId)
	if contract.IsOngoing() {
		msg.BodyKey = localization.KeyTrainingContractNowOngoingBody
		msg.BodyArgs = []interface{}{trainerName}
	} else {
		msg.BodyKey = localization.KeyTrainingContractEndDateChangedBody
		msg.BodyArgs = []interface{}{trainerName, command.EndDate}
	}
	if _, err := s.notificationService.PushMessage(ctx, msg); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send contract end date change push",
			zap.Error(err),
			zap.String("contract_id", contract.Id.String()))
	}

	dto := dtos.ToTrainingContractDto(contract, user.Type)
	return &dto, nil
}

// openRenewalConflict is the 409 for an action blocked by a renewal that has
// not started yet, worded for whether it is still pending or already accepted.
func openRenewalConflict(open *entities.TrainingContract, pendingKey, scheduledKey string) error {
	if open.ContractStatus == valueobjects.Scheduled {
		return errors.NewConflictError(errors.ErrContractAlreadyExists, scheduledKey)
	}
	return errors.NewConflictError(errors.ErrContractAlreadyExists, pendingKey)
}

// notifyRenewalCancelled syncs both parties after a scheduled renewal is
// called off and tells the other party their current contract still ends on
// the renewal's start date.
func (s *TrainingContractService) notifyRenewalCancelled(ctx context.Context, renewal *entities.TrainingContract, actorId uuid.UUID) {
	if err := s.notificationService.SilentSync(ctx, uuid.UUIDs{renewal.ClientId, renewal.TrainerId}, SyncTrainingContracts, SyncClients); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send silent sync notification for cancelled renewal",
			zap.Error(err),
			zap.String("contract_id", renewal.Id.String()))
	}

	receiverId := renewal.TrainerId
	if actorId == renewal.TrainerId {
		receiverId = renewal.ClientId
	}

	renewalId := renewal.Id
	if _, err := s.notificationService.PushMessage(ctx, &interfaces.PushMessage{
		AccountIds: uuid.UUIDs{receiverId},
		TitleKey:   localization.KeyTrainingContractRenewalCancelledTitle,
		BodyKey:    localization.KeyTrainingContractRenewalCancelledBody,
		BodyArgs: []interface{}{
			otherPartyName(renewal, receiverId),
			time.Time(renewal.StartDate).Format(utils.DateOnlyLayout),
		},
		Action:      ActionOpenTrainingContract,
		Id:          &renewalId,
		SyncTargets: []string{SyncTrainingContracts},
	}); err != nil {
		s.logger.ErrorContext(ctx, "Failed to send renewal cancelled push",
			zap.Error(err),
			zap.String("receiver_id", receiverId.String()),
			zap.String("contract_id", renewal.Id.String()))
	}
}

// otherPartyName returns the name of the contract party who is NOT recipientId,
// for notification copy. Uses the preloaded Client/Trainer.
func otherPartyName(contract *entities.TrainingContract, recipientId uuid.UUID) string {
	if recipientId == contract.ClientId {
		return strings.TrimSpace(contract.Trainer.GetFullName())
	}
	return strings.TrimSpace(contract.Client.GetFullName())
}
