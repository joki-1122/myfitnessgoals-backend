package db

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"
)

func toDbTrainer(trainer *entities.Trainer) *Trainer {
	t := &Trainer{
		Id:                            trainer.Id,
		FirstName:                     trainer.FirstName,
		LastName:                      trainer.LastName,
		Sex:                           string(trainer.Sex),
		DateOfBirth:                   time.Time(trainer.DateOfBirth),
		IsInternal:                    trainer.IsInternal,
		CreatedAt:                     trainer.CreatedAt,
		UpdatedAt:                     trainer.UpdatedAt,
		DeletedAt:                     trainer.DeletedAt,
		PortfolioActivationNotifiedAt: trainer.PortfolioActivationNotifiedAt,
	}

	return t
}

func toTrainers(dbTrainers []Trainer) []entities.Trainer {

	mappedTrainers := make([]entities.Trainer, 0, len(dbTrainers))

	for i := range dbTrainers {
		mappedTrainer := toTrainer(&dbTrainers[i])
		mappedTrainers = append(mappedTrainers, *mappedTrainer)
	}

	return mappedTrainers
}

func toTrainer(trainer *Trainer) *entities.Trainer {
	t := &entities.Trainer{
		Id:          trainer.Id,
		FirstName:   trainer.FirstName,
		LastName:    trainer.LastName,
		Sex:         valueobjects.Sex(trainer.Sex),
		DateOfBirth: valueobjects.DateOfBirth(trainer.DateOfBirth),
		IsInternal:  trainer.IsInternal,
		CreatedAt:   trainer.CreatedAt,
		UpdatedAt:   trainer.UpdatedAt,
		DeletedAt:   trainer.DeletedAt,

		PortfolioActivationNotifiedAt: trainer.PortfolioActivationNotifiedAt,

		Account: toAccount(trainer.Account),
	}

	return t
}
