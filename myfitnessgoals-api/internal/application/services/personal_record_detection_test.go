package services

import (
	"testing"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadPtr(grams int) *valueobjects.LoadInGrams {
	l := valueobjects.LoadInGrams(grams)
	return &l
}

func distPtr(mm int) *valueobjects.DistanceInMillimeters {
	d := valueobjects.DistanceInMillimeters(mm)
	return &d
}

func intPtrPR(v int) *int {
	return &v
}

func weightRepsTemplate(id uuid.UUID) *entities.ExerciseTemplate {
	return &entities.ExerciseTemplate{Id: id, NameEn: "Bench Press", Modality: valueobjects.ModalityWeightAndReps}
}

func detectionWorkout(exercises ...entities.Exercise) *entities.Workout {
	return &entities.Workout{
		Id:        uuid.New(),
		StartTime: time.Now().UTC(),
		Exercises: exercises,
	}
}

func TestDetectNewPersonalRecords_WarmUpAndDropSetsExcluded(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.WarmUp, LoadInGrams: loadPtr(50000), Reps: intPtrPR(5)},
			{Id: uuid.New(), Type: valueobjects.Drop, LoadInGrams: loadPtr(60000), Reps: intPtrPR(5)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)
	assert.Empty(t, records, "warm-up and drop sets must never produce a personal record")
}

func TestDetectNewPersonalRecords_DeletedSetsExcluded(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}
	deletedAt := time.Now().UTC()

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(50000), Reps: intPtrPR(5), DeletedAt: &deletedAt},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)
	assert.Empty(t, records)
}

func TestDetectNewPersonalRecords_HeaviestLoad_FirstEverRecord(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}
	heaviestSetId := uuid.New()

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(80000), Reps: intPtrPR(5)},
			{Id: heaviestSetId, Type: valueobjects.Normal, LoadInGrams: loadPtr(100000), Reps: intPtrPR(3)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)

	heaviest := findRecord(records, valueobjects.RecordHeaviestLoad)
	require.NotNil(t, heaviest)
	assert.Equal(t, 100000, *heaviest.LoadInGrams)
	require.NotNil(t, heaviest.SetId)
	assert.Equal(t, heaviestSetId, *heaviest.SetId)
}

func TestDetectNewPersonalRecords_DoesNotBeatExistingBest(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}

	existing := []entities.PersonalRecord{
		{ExerciseTemplateId: templateId, RecordType: valueobjects.RecordHeaviestLoad, LoadInGrams: intPtrPR(120000)},
	}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(100000), Reps: intPtrPR(5)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, existing, false)
	assert.Nil(t, findRecord(records, valueobjects.RecordHeaviestLoad), "100kg does not beat the existing 120kg record")
}

func TestDetectNewPersonalRecords_BeatsExistingBest(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}

	existing := []entities.PersonalRecord{
		{ExerciseTemplateId: templateId, RecordType: valueobjects.RecordHeaviestLoad, LoadInGrams: intPtrPR(90000)},
	}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(100000), Reps: intPtrPR(5)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, existing, false)
	heaviest := findRecord(records, valueobjects.RecordHeaviestLoad)
	require.NotNil(t, heaviest)
	assert.Equal(t, 100000, *heaviest.LoadInGrams)
}

func TestDetectNewPersonalRecords_BestSetVolume(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}
	bestSetId := uuid.New()

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			// volume 400 (80kg x 5)
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(80000), Reps: intPtrPR(5)},
			// volume 500 (50kg x 10) — highest single-set volume even though load is lower
			{Id: bestSetId, Type: valueobjects.Normal, LoadInGrams: loadPtr(50000), Reps: intPtrPR(10)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)
	bestVolume := findRecord(records, valueobjects.RecordBestSetVolume)
	require.NotNil(t, bestVolume)
	assert.Equal(t, 500000, *bestVolume.LoadInGrams)
	require.NotNil(t, bestVolume.SetId)
	assert.Equal(t, bestSetId, *bestVolume.SetId)
}

func TestDetectNewPersonalRecords_BestSessionVolumeAggregatesAcrossSetsAndExercises(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}

	// Same exercise appears twice in one workout (e.g. superset structure) —
	// session volume must sum across both entries.
	workout := detectionWorkout(
		entities.Exercise{
			ExerciseTemplateId: templateId,
			Sets: []entities.Set{
				{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(80000), Reps: intPtrPR(5)}, // 400000
				{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(80000), Reps: intPtrPR(5)}, // 400000
			},
		},
		entities.Exercise{
			ExerciseTemplateId: templateId,
			Sets: []entities.Set{
				{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(80000), Reps: intPtrPR(5)}, // 400000
			},
		},
	)

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)
	sessionVolume := findRecord(records, valueobjects.RecordBestSessionVolume)
	require.NotNil(t, sessionVolume)
	assert.Equal(t, 1200000, *sessionVolume.LoadInGrams)
	assert.Nil(t, sessionVolume.SetId, "session volume is not tied to a single set")
}

func TestDetectNewPersonalRecords_EstimatedOneRepMax(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			// Epley: 100kg x 5 -> 100000 * (1 + 5/30) = 116666.67 -> rounds to 116667
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(100000), Reps: intPtrPR(5)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)
	oneRM := findRecord(records, valueobjects.RecordEstimatedOneRepMax)
	require.NotNil(t, oneRM)
	assert.Equal(t, 116667, *oneRM.LoadInGrams)
}

func TestDetectNewPersonalRecords_ModalityGatesApplicableTypes(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	// Bodyweight-reps modality only tracks most_reps — not heaviest_load, volume, or 1RM.
	templates := map[uuid.UUID]*entities.ExerciseTemplate{
		templateId: {Id: templateId, NameEn: "Pull-up", Modality: valueobjects.ModalityBodyweightReps},
	}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, Reps: intPtrPR(12)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)
	require.Len(t, records, 1)
	assert.Equal(t, valueobjects.RecordMostReps, records[0].RecordType)
}

func TestDetectNewPersonalRecords_LongestDurationAndDistance(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{
		templateId: {Id: templateId, NameEn: "Row", Modality: valueobjects.ModalityDistanceAndDuration},
	}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, DurationInSeconds: intPtrPR(600), DistanceInMillimeters: distPtr(2000000)},
		},
	})

	records := detectNewPersonalRecords(userId, workout, templates, nil, false)

	duration := findRecord(records, valueobjects.RecordLongestDuration)
	require.NotNil(t, duration)
	assert.Equal(t, 600, *duration.DurationInSeconds)

	distance := findRecord(records, valueobjects.RecordLongestDistance)
	require.NotNil(t, distance)
	assert.Equal(t, 2000000, *distance.DistanceInMillimeters)
}

func TestDetectNewPersonalRecords_DeloadSessionExcludesAllRecordTypes(t *testing.T) {
	userId, templateId := uuid.New(), uuid.New()
	templates := map[uuid.UUID]*entities.ExerciseTemplate{templateId: weightRepsTemplate(templateId)}

	workout := detectionWorkout(entities.Exercise{
		ExerciseTemplateId: templateId,
		Sets: []entities.Set{
			{Id: uuid.New(), Type: valueobjects.Normal, LoadInGrams: loadPtr(100000), Reps: intPtrPR(5)},
		},
	})

	deloadRecords := detectNewPersonalRecords(userId, workout, templates, nil, true)
	assert.Empty(t, deloadRecords, "a deload session must never produce a personal record of any type")

	controlRecords := detectNewPersonalRecords(userId, workout, templates, nil, false)
	assert.NotEmpty(t, controlRecords, "the same workout must produce records when isDeload is false, proving the exclusion isn't vacuous")
}

func findRecord(records []*entities.PersonalRecord, recordType valueobjects.PersonalRecordType) *entities.PersonalRecord {
	for _, r := range records {
		if r.RecordType == recordType {
			return r
		}
	}
	return nil
}
