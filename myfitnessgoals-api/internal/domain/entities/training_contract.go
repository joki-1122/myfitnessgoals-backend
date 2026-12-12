package entities

import (
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

const (
	InitiatedByClient  string = "client"
	InitiatedByTrainer string = "trainer"
)

type TrainingContract struct {
	Id        uuid.UUID
	ClientId  uuid.UUID
	TrainerId uuid.UUID
	StartDate valueobjects.ContractStartDate
	// EndDate is nil for an ongoing contract: it runs until one side ends it.
	EndDate        *valueobjects.ContractEndDate
	ContractStatus valueobjects.ContractStatus
	InitiatedBy    string
	// RenewedFromId is set on a renewal: the contract it continues. Once
	// accepted it stays Scheduled until that contract ends.
	RenewedFromId *uuid.UUID

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time

	Client  Client
	Trainer Trainer
}

// NewTrainingContract creates a pending contract. An empty startDate means
// today; an empty endDate makes the contract ongoing.
func NewTrainingContract(
	startDate string,
	endDate string,
	trainerId uuid.UUID,
	clientId uuid.UUID,
	initiatedBy string) (*TrainingContract, error) {

	if initiatedBy != InitiatedByClient && initiatedBy != InitiatedByTrainer {
		return nil, errors.NewValidationError(
			errors.ErrRequiredField,
			"invalid_initiator_type",
			map[string]interface{}{"initiated_by": initiatedBy},
		)
	}

	contractStatus, err := valueobjects.NewContractStatus(string(valueobjects.Pending))
	if err != nil {
		return nil, err
	}

	if startDate == "" {
		startDate = time.Now().Format(utils.DateOnlyLayout)
	}
	parsedStartDate, err := valueobjects.NewContractStartDate(startDate)
	if err != nil {
		return nil, err
	}

	parsedEndDate, err := parseOptionalEndDate(endDate, time.Time(*parsedStartDate))
	if err != nil {
		return nil, err
	}

	return &TrainingContract{
		Id:             uuid.New(),
		StartDate:      *parsedStartDate,
		EndDate:        parsedEndDate,
		ContractStatus: contractStatus,
		TrainerId:      trainerId,
		ClientId:       clientId,
		InitiatedBy:    initiatedBy,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}, nil
}

// parseOptionalEndDate returns nil (ongoing) for an empty endDate. A set end
// date must not be in the past and must not fall before the contract starts.
func parseOptionalEndDate(endDate string, start time.Time) (*valueobjects.ContractEndDate, error) {
	if endDate == "" {
		return nil, nil
	}

	parsed, err := valueobjects.NewContractEndDate(endDate)
	if err != nil {
		return nil, err
	}

	if time.Time(*parsed).Before(start) {
		return nil, errors.NewValidationError(
			errors.ErrStartDateAfterEnd,
			"contract_end_date_before_start",
			map[string]interface{}{
				"field":         "end_date",
				"start_date":    start.Format(utils.DateOnlyLayout),
				"provided_date": endDate,
			},
		)
	}
	return parsed, nil
}

// IsOngoing reports whether the contract has no end date.
func (contract *TrainingContract) IsOngoing() bool {
	return contract.EndDate == nil
}

// ChangeEndDate lets the trainer set, move or remove (empty endDate) the end
// of an active contract, so a collaboration can continue or wind down without
// a renewal request. Ending it right away is Cancel.
func (contract *TrainingContract) ChangeEndDate(userId uuid.UUID, userType, endDate string) error {
	if contract.ContractStatus != valueobjects.Active {
		return errors.NewValidationError(
			errors.ErrInvalidContractState,
			"only_active_training_contract_end_date_can_be_changed",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Active),
				"action":         "change_end_date",
			},
		)
	}

	if userType != TrainerAccount || userId != contract.TrainerId {
		return errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"only_trainer_can_change_training_contract_end_date",
		)
	}

	parsed, err := parseOptionalEndDate(endDate, time.Time(contract.StartDate))
	if err != nil {
		return err
	}

	contract.EndDate = parsed
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

func (contract *TrainingContract) Accept(userId uuid.UUID, userType string) error {
	if err := contract.ValidateCanAccept(userId, userType); err != nil {
		return err
	}

	contract.ContractStatus = valueobjects.Active
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

// AcceptRenewal accepts a renewal of a contract that is still running. The
// renewal waits as Scheduled and takes over when that contract ends
// (Activate), so the current term is never cut short.
func (contract *TrainingContract) AcceptRenewal(userId uuid.UUID, userType string) error {
	if err := contract.ValidateCanAccept(userId, userType); err != nil {
		return err
	}

	contract.ContractStatus = valueobjects.Scheduled
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

// Activate starts a scheduled renewal once the contract it continues has ended.
func (contract *TrainingContract) Activate() error {
	if contract.ContractStatus != valueobjects.Scheduled {
		return errors.NewValidationError(
			errors.ErrInvalidContractState,
			"only_scheduled_training_contract_can_be_activated",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Scheduled),
				"action":         "activate",
			},
		)
	}

	contract.ContractStatus = valueobjects.Active
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

func (contract *TrainingContract) ValidateCanAccept(userId uuid.UUID, userType string) error {
	if contract.ContractStatus != valueobjects.Pending {
		return errors.NewValidationError(
			errors.ErrInvalidContractState,
			"only_pending_training_contract_can_be_accepted",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Pending),
				"action":         "accept",
			},
		)
	}

	// Logic is direction-aware: the "Target" of the request accepts it
	canAccept := false
	if contract.InitiatedBy == InitiatedByClient && userType == TrainerAccount && userId == contract.TrainerId {
		canAccept = true
	} else if contract.InitiatedBy == InitiatedByTrainer && userType == ClientAccount && userId == contract.ClientId {
		canAccept = true
	}

	if !canAccept {
		return errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"user_not_authorized_to_accept_this_training_contract",
		)
	}

	return nil
}

func (contract *TrainingContract) Reject(userId uuid.UUID, userType string) error {
	if contract.ContractStatus != valueobjects.Pending {
		return errors.NewValidationError(
			errors.ErrInvalidContractState,
			"only_pending_training_contract_can_be_rejected",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Pending),
				"action":         "reject",
			},
		)
	}

	// Logic is direction-aware: the "Target" of the request rejects it
	canReject := false
	if contract.InitiatedBy == InitiatedByClient && userType == TrainerAccount && userId == contract.TrainerId {
		canReject = true
	} else if contract.InitiatedBy == InitiatedByTrainer && userType == ClientAccount && userId == contract.ClientId {
		canReject = true
	}

	if !canReject {
		return errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"user_not_authorized_to_reject_this_training_contract",
		)
	}

	contract.ContractStatus = valueobjects.Rejected
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

// Withdraw lets the party who sent a pending request take it back before the
// recipient answers. Unlike Reject (recipient-only), only the initiator may withdraw.
func (contract *TrainingContract) Withdraw(userId uuid.UUID, userType string) error {
	if contract.ContractStatus != valueobjects.Pending {
		return errors.NewValidationError(
			errors.ErrInvalidContractState,
			"only_pending_training_contract_can_be_withdrawn",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Pending),
				"action":         "withdraw",
			},
		)
	}

	isInitiator := (contract.InitiatedBy == InitiatedByClient && userType == ClientAccount && userId == contract.ClientId) ||
		(contract.InitiatedBy == InitiatedByTrainer && userType == TrainerAccount && userId == contract.TrainerId)
	if !isInitiator {
		return errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"user_not_authorized_to_withdraw_this_training_contract",
		)
	}

	contract.ContractStatus = valueobjects.Withdrawn
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

// RecipientId returns the party a request was sent to (the one who can accept or reject it).
func (contract *TrainingContract) RecipientId() uuid.UUID {
	if contract.InitiatedBy == InitiatedByClient {
		return contract.TrainerId
	}
	return contract.ClientId
}

// Cancel ends an active contract, or calls off a scheduled renewal before it
// starts. Either party may do both.
func (contract *TrainingContract) Cancel(userId uuid.UUID, userType string) error {
	if contract.ContractStatus != valueobjects.Active && contract.ContractStatus != valueobjects.Scheduled {
		return errors.NewValidationError(
			errors.ErrCannotCancelContract,
			"only_active_training_contract_can_be_cancelled",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Active),
				"action":         "cancel",
			},
		)
	}

	if userType == TrainerAccount && contract.TrainerId != userId {
		return errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"trainer_can_cancel_only_own_training_contracts",
		)
	}

	if userType == ClientAccount && contract.ClientId != userId {
		return errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"client_can_cancel_only_own_training_contracts",
		)
	}

	contract.ContractStatus = valueobjects.Cancelled
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

func (contract *TrainingContract) Expire() error {
	if contract.ContractStatus != valueobjects.Active {
		return errors.NewValidationError(
			errors.ErrInvalidContractState,
			"only_active_training_contract_can_be_expired",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Active),
				"action":         "expire",
			},
		)
	}

	contract.ContractStatus = valueobjects.Completed
	contract.UpdatedAt = time.Now().UTC()
	return nil
}

// NewRenewal creates a renewal request for this contract: a new pending
// contract for the same pair that starts when this one ends and runs until
// endDate. Either party of an active fixed-term contract may ask; the
// other party accepts or rejects it like any other request.
func (contract *TrainingContract) NewRenewal(userId uuid.UUID, userType, endDate string) (*TrainingContract, error) {
	if contract.ContractStatus != valueobjects.Active || contract.IsOngoing() {
		return nil, errors.NewValidationError(
			errors.ErrInvalidContractState,
			"contract_renewal_not_allowed",
			map[string]interface{}{
				"current_state":  string(contract.ContractStatus),
				"required_state": string(valueobjects.Active),
				"action":         "renew",
			},
		)
	}

	var initiatedBy string
	switch {
	case userType == TrainerAccount && userId == contract.TrainerId:
		initiatedBy = InitiatedByTrainer
	case userType == ClientAccount && userId == contract.ClientId:
		initiatedBy = InitiatedByClient
	default:
		return nil, errors.NewForbiddenError(
			errors.ErrUnauthorizedContractAccess,
			"user_not_authorized_to_renew_this_training_contract",
		)
	}

	currentEnd := time.Time(*contract.EndDate)
	renewal, err := NewTrainingContract(
		currentEnd.Format(utils.DateOnlyLayout),
		endDate,
		contract.TrainerId,
		contract.ClientId,
		initiatedBy,
	)
	if err != nil {
		return nil, err
	}

	if renewal.IsOngoing() || !time.Time(*renewal.EndDate).After(currentEnd) {
		return nil, errors.NewValidationError(
			errors.ErrStartDateAfterEnd,
			"contract_renewal_end_date_invalid",
			map[string]interface{}{
				"field":         "end_date",
				"current_end":   currentEnd.Format(utils.DateOnlyLayout),
				"provided_date": endDate,
			},
		)
	}

	renewedFrom := contract.Id
	renewal.RenewedFromId = &renewedFrom
	return renewal, nil
}

// IsRenewal reports whether this contract continues an earlier one.
func (contract *TrainingContract) IsRenewal() bool {
	return contract.RenewedFromId != nil
}

// CompleteForRenewal closes this contract because an accepted renewal takes
// over right away (its start date has arrived), so a pair never has two active
// contracts at once. A contract that is no longer active is left untouched.
func (contract *TrainingContract) CompleteForRenewal() bool {
	if contract.ContractStatus != valueobjects.Active {
		return false
	}
	contract.ContractStatus = valueobjects.Completed
	contract.UpdatedAt = time.Now().UTC()
	return true
}
