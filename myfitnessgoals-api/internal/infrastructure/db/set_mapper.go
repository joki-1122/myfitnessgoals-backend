package db

import (
	"myfitnessgoals-api/internal/application/converters"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

// Set => dbSet
func toDbSet(set *entities.Set) *Set {
	dbSet := &Set{
		Id:          set.Id,
		Index:       set.Index,
		Type:        string(set.Type),
		ExerciseId:  set.ExerciseId,
		LoadInGrams: converters.ConvertToIntPointer(set.LoadInGrams),

		Reps:                  set.Reps,
		DistanceInMillimeters: converters.ConvertToIntPointer(set.DistanceInMillimeters),
		DurationSeconds:       set.DurationInSeconds,
		RPE:                   converters.ConvertToIntPointer(set.RPE),

		PrescribedWeightInGrams: converters.ConvertToIntPointer(set.PrescribedWeightInGrams),
		PrescribedMinReps:       set.PrescribedMinReps,
		PrescribedMaxReps:       set.PrescribedMaxReps,
		PrescribedPercent1RM:    set.PrescribedPercent1RM,

		CreatedAt: set.CreatedAt,
		UpdatedAt: set.UpdatedAt,
		DeletedAt: set.DeletedAt,
	}
	if set.PrescriptionTargetType != "" {
		targetType := string(set.PrescriptionTargetType)
		dbSet.PrescriptionTargetType = &targetType
	}
	return dbSet
}

// setUpdateFields builds the explicit column map used to persist an existing
// set via GORM's Updates(map). A plain Save() won't reliably clear pointer
// fields to NULL, so every column on the Set model must appear in this map,
// or edits to that column validate fine but silently stop persisting.
func setUpdateFields(set *Set) map[string]interface{} {
	return map[string]interface{}{
		"index":                set.Index,
		"type":                 set.Type,
		"exercise_id":          set.ExerciseId,
		"load_in_grams":        set.LoadInGrams,
		"reps":                 set.Reps,
		"distance_millimeters": set.DistanceInMillimeters,
		"duration_seconds":     set.DurationSeconds,
		"rpe":                  set.RPE,
		"updated_at":           set.UpdatedAt,
		"deleted_at":           set.DeletedAt,

		"prescription_target_type":   set.PrescriptionTargetType,
		"prescribed_weight_in_grams": set.PrescribedWeightInGrams,
		"prescribed_min_reps":        set.PrescribedMinReps,
		"prescribed_max_reps":        set.PrescribedMaxReps,
		"prescribed_percent_1rm":     set.PrescribedPercent1RM,
	}
}

func toDbSets(sets []entities.Set) []*Set {
	dbSets := make([]*Set, 0, len(sets))
	for i := range sets {
		dbSets = append(dbSets, toDbSet(&sets[i]))
	}
	return dbSets
}

// []dbSet => []Set
func toSets(dbSets []*Set) []entities.Set {
	sets := make([]entities.Set, 0, len(dbSets))
	for _, dbSet := range dbSets {
		sets = append(sets, *toSet(dbSet)) // dereference pointer
	}
	return sets
}

// dbSet => Set
func toSet(dbSet *Set) *entities.Set {
	set := &entities.Set{
		Id:          dbSet.Id,
		Index:       dbSet.Index,
		Type:        valueobjects.SetType(dbSet.Type),
		ExerciseId:  dbSet.ExerciseId,
		LoadInGrams: (*valueobjects.LoadInGrams)(dbSet.LoadInGrams),

		Reps:                  dbSet.Reps,
		DistanceInMillimeters: (*valueobjects.DistanceInMillimeters)(dbSet.DistanceInMillimeters),
		DurationInSeconds:     dbSet.DurationSeconds,
		RPE:                   (*valueobjects.RPE)(dbSet.RPE),

		PrescribedWeightInGrams: (*valueobjects.LoadInGrams)(dbSet.PrescribedWeightInGrams),
		PrescribedMinReps:       dbSet.PrescribedMinReps,
		PrescribedMaxReps:       dbSet.PrescribedMaxReps,
		PrescribedPercent1RM:    dbSet.PrescribedPercent1RM,

		CreatedAt: dbSet.CreatedAt,
		UpdatedAt: dbSet.UpdatedAt,
		DeletedAt: dbSet.DeletedAt,
	}
	if dbSet.PrescriptionTargetType != nil {
		set.PrescriptionTargetType = valueobjects.PrescriptionTargetType(*dbSet.PrescriptionTargetType)
	}

	return set
}
