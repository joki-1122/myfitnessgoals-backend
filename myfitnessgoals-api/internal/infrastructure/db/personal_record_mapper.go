package db

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func toPersonalRecord(dbRecord *PersonalRecord) *entities.PersonalRecord {
	return &entities.PersonalRecord{
		Id:                    dbRecord.Id,
		UserId:                dbRecord.UserId,
		ExerciseTemplateId:    dbRecord.ExerciseTemplateId,
		RecordType:            valueobjects.PersonalRecordType(dbRecord.RecordType),
		LoadInGrams:           dbRecord.LoadInGrams,
		Reps:                  dbRecord.Reps,
		DurationInSeconds:     dbRecord.DurationSeconds,
		DistanceInMillimeters: dbRecord.DistanceMillimeters,
		WorkoutId:             dbRecord.WorkoutId,
		SetId:                 dbRecord.SetId,
		AchievedAt:            dbRecord.AchievedAt,
		CreatedAt:             dbRecord.CreatedAt,
		UpdatedAt:             dbRecord.UpdatedAt,
		DeletedAt:             dbRecord.DeletedAt,
	}
}

func toPersonalRecords(dbRecords []PersonalRecord) []entities.PersonalRecord {
	records := make([]entities.PersonalRecord, 0, len(dbRecords))
	for i := range dbRecords {
		records = append(records, *toPersonalRecord(&dbRecords[i]))
	}
	return records
}

func toDbPersonalRecord(entity *entities.PersonalRecord) *PersonalRecord {
	return &PersonalRecord{
		Id:                  entity.Id,
		UserId:              entity.UserId,
		ExerciseTemplateId:  entity.ExerciseTemplateId,
		RecordType:          string(entity.RecordType),
		LoadInGrams:         entity.LoadInGrams,
		Reps:                entity.Reps,
		DurationSeconds:     entity.DurationInSeconds,
		DistanceMillimeters: entity.DistanceInMillimeters,
		WorkoutId:           entity.WorkoutId,
		SetId:               entity.SetId,
		AchievedAt:          entity.AchievedAt,
		CreatedAt:           entity.CreatedAt,
		UpdatedAt:           entity.UpdatedAt,
		DeletedAt:           entity.DeletedAt,
	}
}
