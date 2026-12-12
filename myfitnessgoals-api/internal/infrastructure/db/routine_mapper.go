package db

import (
	"myfitnessgoals-api/internal/domain/entities"
)

func toDbRoutine(entity *entities.Routine) *Routine {
	return &Routine{
		Id:        entity.Id,
		Title:     entity.Title,
		UserId:    entity.UserId,
		CreatedBy: entity.CreatedBy,
		ProgramId: entity.ProgramId,
		Exercises: toDbExercises(entity.Exercises),

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}

func toRoutine(dbRoutine *Routine) *entities.Routine {
	return &entities.Routine{
		Id:        dbRoutine.Id,
		Title:     dbRoutine.Title,
		UserId:    dbRoutine.UserId,
		CreatedBy: dbRoutine.CreatedBy,
		ProgramId: dbRoutine.ProgramId,
		Exercises: toExercises(dbRoutine.Exercises),

		CreatedAt: dbRoutine.CreatedAt,
		UpdatedAt: dbRoutine.UpdatedAt,
		DeletedAt: dbRoutine.DeletedAt,
	}
}

func toRoutines(dbRoutines []Routine) []entities.Routine {
	domainEntities := make([]entities.Routine, 0, len(dbRoutines))

	for i := range dbRoutines {
		domainEntities = append(domainEntities, *toRoutine(&dbRoutines[i]))
	}

	return domainEntities
}
