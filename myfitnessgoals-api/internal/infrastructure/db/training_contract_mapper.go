package db

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

func toDbTrainingContract(trainingContract *entities.TrainingContract) *TrainingContract {

	t := &TrainingContract{
		Id:             trainingContract.Id,
		StartDate:      time.Time(trainingContract.StartDate),
		EndDate:        toDbContractEndDate(trainingContract.EndDate),
		ContractStatus: string(trainingContract.ContractStatus),
		InitiatedBy:    trainingContract.InitiatedBy,
		RenewedFromId:  trainingContract.RenewedFromId,
		CreatedAt:      trainingContract.CreatedAt,
		UpdatedAt:      trainingContract.UpdatedAt,
		TrainerId:      trainingContract.TrainerId,
		ClientId:       trainingContract.ClientId,
		DeletedAt:      trainingContract.DeletedAt,
	}

	return t
}

func toTrainingContracts(dbContracts []TrainingContract) []entities.TrainingContract {
	contracts := make([]entities.TrainingContract, 0, len(dbContracts))

	for i := range dbContracts {
		c := toTrainingContract(&dbContracts[i])
		contracts = append(contracts, c)
	}

	return contracts
}

func toTrainingContract(dbContract *TrainingContract) entities.TrainingContract {
	contract := entities.TrainingContract{
		Id:             dbContract.Id,
		StartDate:      valueobjects.ContractStartDate(dbContract.StartDate),
		EndDate:        toContractEndDate(dbContract.EndDate),
		ContractStatus: valueobjects.ContractStatus(dbContract.ContractStatus),
		InitiatedBy:    dbContract.InitiatedBy,
		RenewedFromId:  dbContract.RenewedFromId,
		CreatedAt:      dbContract.CreatedAt,
		UpdatedAt:      dbContract.UpdatedAt,
		TrainerId:      dbContract.TrainerId,
		ClientId:       dbContract.ClientId,
		DeletedAt:      dbContract.DeletedAt,
	}

	// Map Client if preloaded
	if dbContract.Client.Id != uuid.Nil {
		contract.Client = *toClient(&dbContract.Client)
	}

	// Map Trainer if preloaded
	if dbContract.Trainer.Id != uuid.Nil {
		contract.Trainer = *toTrainer(&dbContract.Trainer)
	}

	return contract
}

func toDbContractEndDate(endDate *valueobjects.ContractEndDate) *time.Time {
	if endDate == nil {
		return nil
	}
	t := time.Time(*endDate)
	return &t
}

// toContractEndDate maps NULL, and the zero date older rows may hold, to an
// ongoing contract.
func toContractEndDate(endDate *time.Time) *valueobjects.ContractEndDate {
	if endDate == nil || endDate.IsZero() {
		return nil
	}
	d := valueobjects.ContractEndDate(*endDate)
	return &d
}
