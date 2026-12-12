package services

import (
	"math"
	"time"

	"myfitnessgoals-api/internal/application/converters"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

// qualifyingSet is a normal-effort set (never a warm-up or drop set — those
// are never fresh max-effort attempts) flattened out of a workout, ready to
// be compared against existing personal records.
type qualifyingSet struct {
	setId               uuid.UUID
	loadGrams           *int
	reps                *int
	durationSeconds     *int
	distanceMillimeters *int
}

// detectNewPersonalRecords compares every qualifying set in a freshly-built
// (not yet persisted) workout against the user's current bests and returns
// one new, unpersisted PersonalRecord per (exercise, type) that was beaten.
// templates must contain every ExerciseTemplateId referenced by workout's
// exercises; currentBests is the user's existing bests for those same
// exercises (nil/empty entries are fine — everything reads as a first-ever
// record in that case). isDeload must be true when the workout was completed
// from a deload-flagged scheduled session — a suppressed-intensity effort is
// never a genuine capability max, so no record of any type is detected.
func detectNewPersonalRecords(
	userId uuid.UUID,
	workout *entities.Workout,
	templates map[uuid.UUID]*entities.ExerciseTemplate,
	currentBests []entities.PersonalRecord,
	isDeload bool,
) []*entities.PersonalRecord {

	if isDeload {
		return nil
	}

	setsByTemplate := make(map[uuid.UUID][]qualifyingSet)
	for i := range workout.Exercises {
		exercise := &workout.Exercises[i]
		for j := range exercise.Sets {
			set := &exercise.Sets[j]
			if set.IsDeleted() {
				continue
			}
			if set.Type != valueobjects.Normal && set.Type != valueobjects.Failure {
				continue
			}
			setsByTemplate[exercise.ExerciseTemplateId] = append(setsByTemplate[exercise.ExerciseTemplateId], qualifyingSet{
				setId:               set.Id,
				loadGrams:           converters.ConvertToIntPointer(set.LoadInGrams),
				reps:                set.Reps,
				durationSeconds:     set.DurationInSeconds,
				distanceMillimeters: converters.ConvertToIntPointer(set.DistanceInMillimeters),
			})
		}
	}

	bestByExerciseType := make(map[uuid.UUID]map[valueobjects.PersonalRecordType]entities.PersonalRecord, len(currentBests))
	for i := range currentBests {
		best := &currentBests[i]
		if bestByExerciseType[best.ExerciseTemplateId] == nil {
			bestByExerciseType[best.ExerciseTemplateId] = make(map[valueobjects.PersonalRecordType]entities.PersonalRecord)
		}
		bestByExerciseType[best.ExerciseTemplateId][best.RecordType] = *best
	}

	var newRecords []*entities.PersonalRecord
	for templateId, sets := range setsByTemplate {
		template, ok := templates[templateId]
		if !ok {
			continue // defensive: shouldn't happen if the caller fetched all referenced templates
		}
		existing := bestByExerciseType[templateId]

		for _, recordType := range template.Modality.ApplicableRecordTypes() {
			existingRec := existing[recordType]
			var rec *entities.PersonalRecord
			switch recordType {
			case valueobjects.RecordHeaviestLoad:
				rec = detectHeaviestLoad(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			case valueobjects.RecordBestSetVolume:
				rec = detectBestSetVolume(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			case valueobjects.RecordBestSessionVolume:
				rec = detectBestSessionVolume(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			case valueobjects.RecordEstimatedOneRepMax:
				rec = detectEstimatedOneRepMax(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			case valueobjects.RecordMostReps:
				rec = detectMostReps(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			case valueobjects.RecordLongestDuration:
				rec = detectLongestDuration(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			case valueobjects.RecordLongestDistance:
				rec = detectLongestDistance(userId, templateId, sets, &existingRec, workout.Id, workout.StartTime)
			}
			if rec != nil {
				newRecords = append(newRecords, rec)
			}
		}
	}

	return newRecords
}

func beats(existing *entities.PersonalRecord, candidate int) bool {
	best := existingBestValue(existing)
	return candidate > best
}

// existingBestValue reads whichever field is populated on an existing record
// (its RecordType determines which one) — 0 (no existing record) if the
// caller passed the zero-value PersonalRecord, meaning this is a first-ever
// record for that exercise+type.
func existingBestValue(existing *entities.PersonalRecord) int {
	switch {
	case existing.LoadInGrams != nil:
		return *existing.LoadInGrams
	case existing.Reps != nil:
		return *existing.Reps
	case existing.DurationInSeconds != nil:
		return *existing.DurationInSeconds
	case existing.DistanceInMillimeters != nil:
		return *existing.DistanceInMillimeters
	default:
		return 0
	}
}

func newRecord(userId, templateId uuid.UUID, recordType valueobjects.PersonalRecordType, loadGrams, reps, durationSeconds, distanceMillimeters *int, workoutId uuid.UUID, setId *uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	rec, err := entities.NewPersonalRecord(userId, templateId, recordType, loadGrams, reps, durationSeconds, distanceMillimeters, workoutId, setId, achievedAt)
	if err != nil {
		return nil // a construction failure here means our own detection logic built an invalid combination — skip rather than crash the workout write
	}
	return rec
}

func detectHeaviestLoad(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	var bestSet *qualifyingSet
	for i := range sets {
		if sets[i].loadGrams == nil {
			continue
		}
		if bestSet == nil || *sets[i].loadGrams > *bestSet.loadGrams {
			bestSet = &sets[i]
		}
	}
	if bestSet == nil || !beats(existing, *bestSet.loadGrams) {
		return nil
	}
	return newRecord(userId, templateId, valueobjects.RecordHeaviestLoad, bestSet.loadGrams, nil, nil, nil, workoutId, &bestSet.setId, achievedAt)
}

func detectBestSetVolume(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	var bestSetId uuid.UUID
	bestVolume := -1
	for _, s := range sets {
		if s.loadGrams == nil || s.reps == nil {
			continue
		}
		volume := *s.loadGrams * *s.reps
		if volume > bestVolume {
			bestVolume = volume
			bestSetId = s.setId
		}
	}
	if bestVolume < 0 || !beats(existing, bestVolume) {
		return nil
	}
	return newRecord(userId, templateId, valueobjects.RecordBestSetVolume, &bestVolume, nil, nil, nil, workoutId, &bestSetId, achievedAt)
}

func detectBestSessionVolume(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	total := 0
	hasQualifyingSet := false
	for _, s := range sets {
		if s.loadGrams == nil || s.reps == nil {
			continue
		}
		total += *s.loadGrams * *s.reps
		hasQualifyingSet = true
	}
	if !hasQualifyingSet || !beats(existing, total) {
		return nil
	}
	// Session-level: not tied to a single set.
	return newRecord(userId, templateId, valueobjects.RecordBestSessionVolume, &total, nil, nil, nil, workoutId, nil, achievedAt)
}

func detectEstimatedOneRepMax(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	var bestSetId uuid.UUID
	best1RM := -1
	for _, s := range sets {
		if s.loadGrams == nil || s.reps == nil {
			continue
		}
		oneRM := epley1RMGrams(*s.loadGrams, *s.reps)
		if oneRM > best1RM {
			best1RM = oneRM
			bestSetId = s.setId
		}
	}
	if best1RM < 0 || !beats(existing, best1RM) {
		return nil
	}
	return newRecord(userId, templateId, valueobjects.RecordEstimatedOneRepMax, &best1RM, nil, nil, nil, workoutId, &bestSetId, achievedAt)
}

// epley1RMGrams estimates a one-rep max in grams using the Epley formula —
// linear in weight, so it can run directly on grams without a kg round-trip.
// Matches the formula already used by the on-demand exercise-stats endpoint.
func epley1RMGrams(loadGrams, reps int) int {
	if reps <= 1 {
		return loadGrams
	}
	return int(math.Round(float64(loadGrams) * (1 + float64(reps)/30.0)))
}

func detectMostReps(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	var bestSetId uuid.UUID
	bestReps := -1
	for _, s := range sets {
		if s.reps == nil {
			continue
		}
		if *s.reps > bestReps {
			bestReps = *s.reps
			bestSetId = s.setId
		}
	}
	if bestReps < 0 || !beats(existing, bestReps) {
		return nil
	}
	return newRecord(userId, templateId, valueobjects.RecordMostReps, nil, &bestReps, nil, nil, workoutId, &bestSetId, achievedAt)
}

func detectLongestDuration(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	var bestSetId uuid.UUID
	bestDuration := -1
	for _, s := range sets {
		if s.durationSeconds == nil {
			continue
		}
		if *s.durationSeconds > bestDuration {
			bestDuration = *s.durationSeconds
			bestSetId = s.setId
		}
	}
	if bestDuration < 0 || !beats(existing, bestDuration) {
		return nil
	}
	return newRecord(userId, templateId, valueobjects.RecordLongestDuration, nil, nil, &bestDuration, nil, workoutId, &bestSetId, achievedAt)
}

func detectLongestDistance(userId, templateId uuid.UUID, sets []qualifyingSet, existing *entities.PersonalRecord, workoutId uuid.UUID, achievedAt time.Time) *entities.PersonalRecord {
	var bestSetId uuid.UUID
	bestDistance := -1
	for _, s := range sets {
		if s.distanceMillimeters == nil {
			continue
		}
		if *s.distanceMillimeters > bestDistance {
			bestDistance = *s.distanceMillimeters
			bestSetId = s.setId
		}
	}
	if bestDistance < 0 || !beats(existing, bestDistance) {
		return nil
	}
	return newRecord(userId, templateId, valueobjects.RecordLongestDistance, nil, nil, nil, &bestDistance, workoutId, &bestSetId, achievedAt)
}
