package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

func TestGetSelfExerciseHistory_GroupsByInstanceNewestFirst(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()

	workoutA := uuid.New()
	workoutB := uuid.New()
	exA := uuid.New()
	exB := uuid.New()

	older := time.Date(2026, 5, 25, 9, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 5, 29, 9, 0, 0, 0, time.UTC)

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			sets: []repositories.ClientSetRow{
				{
					WorkoutID:          workoutA,
					WorkoutTitle:       "Full Body I",
					WorkoutStartAt:     older,
					WorkoutCreatedAt:   older,
					ExerciseID:         exA,
					ExerciseTemplateID: templateID,
					SetIndex:           1,
					SetType:            "regular",
				},
				{
					WorkoutID:          workoutB,
					WorkoutTitle:       "Full Body C",
					WorkoutStartAt:     newer,
					WorkoutCreatedAt:   newer,
					ExerciseID:         exB,
					ExerciseTemplateID: templateID,
					SetIndex:           1,
					SetType:            "regular",
					LoadInGrams:        intPtr(60000),
					Reps:               intPtr(8),
					RPE:                intPtr(7),
				},
			},
		},
		current: &currentUserStub{user: &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}},
		logger:  &testLogger{},
	}

	result, err := svc.GetSelfExerciseHistory(context.Background(), templateID, nil, nil, 0)
	require.NoError(t, err)
	require.Len(t, result, 2)

	// Newest first.
	assert.Equal(t, "Full Body C", result[0].WorkoutTitle)
	assert.Equal(t, newer, result[0].PerformedAt)
	require.Len(t, result[0].Sets, 1)
	require.NotNil(t, result[0].Sets[0].LoadKg)
	assert.Equal(t, 60.0, *result[0].Sets[0].LoadKg)
	require.NotNil(t, result[0].Sets[0].Reps)
	assert.Equal(t, 8, *result[0].Sets[0].Reps)

	assert.Equal(t, "Full Body I", result[1].WorkoutTitle)
}

func TestGetSelfExerciseHistory_LimitsSessions(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()

	rows := make([]repositories.ClientSetRow, 0, 3)
	for i := 0; i < 3; i++ {
		ts := time.Date(2026, 5, 20+i, 9, 0, 0, 0, time.UTC)
		rows = append(rows, repositories.ClientSetRow{
			WorkoutID:          uuid.New(),
			WorkoutTitle:       "Session",
			WorkoutStartAt:     ts,
			WorkoutCreatedAt:   ts,
			ExerciseID:         uuid.New(),
			ExerciseTemplateID: templateID,
			SetIndex:           1,
		})
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{sets: rows},
		current:        &currentUserStub{user: &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}},
		logger:         &testLogger{},
	}

	result, err := svc.GetSelfExerciseHistory(context.Background(), templateID, nil, nil, 2)
	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestGetSelfExerciseHistory_InvalidTemplateID(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current:        &currentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount}},
		logger:         &testLogger{},
	}

	_, err := svc.GetSelfExerciseHistory(context.Background(), uuid.Nil, nil, nil, 0)
	require.Error(t, err)
}

func TestGetSelfExerciseStats_ComputesRecordsAndVolume(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()
	workout := uuid.New()
	exercise := uuid.New()

	ts := time.Date(2026, 5, 29, 9, 0, 0, 0, time.UTC)

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			sets: []repositories.ClientSetRow{
				{
					WorkoutID:            workout,
					WorkoutTitle:         "Full Body C",
					WorkoutStartAt:       ts,
					WorkoutCreatedAt:     ts,
					ExerciseID:           exercise,
					ExerciseTemplateID:   templateID,
					ExerciseTemplateName: "Romanian Deadlift",
					Modality:             "weight_and_reps",
					SetIndex:             1,
					LoadInGrams:          intPtr(100000), // 100 kg
					Reps:                 intPtr(5),
				},
				{
					WorkoutID:            workout,
					WorkoutTitle:         "Full Body C",
					WorkoutStartAt:       ts,
					WorkoutCreatedAt:     ts,
					ExerciseID:           exercise,
					ExerciseTemplateID:   templateID,
					ExerciseTemplateName: "Romanian Deadlift",
					Modality:             "weight_and_reps",
					SetIndex:             2,
					LoadInGrams:          intPtr(80000), // 80 kg
					Reps:                 intPtr(10),
				},
			},
		},
		current: &currentUserStub{user: &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}},
		logger:  &testLogger{},
	}

	result, err := svc.GetSelfExerciseStats(context.Background(), templateID, nil, nil, "en")
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Romanian Deadlift", result.ExerciseName)
	assert.Equal(t, 1, result.TotalSessions)
	assert.Equal(t, 2, result.TotalSets)

	// Heaviest load: 100 kg.
	require.NotNil(t, result.HeaviestLoad)
	require.NotNil(t, result.HeaviestLoad.ValueKg)
	assert.Equal(t, 100.0, *result.HeaviestLoad.ValueKg)

	// Most reps: 10.
	require.NotNil(t, result.MostReps)
	require.NotNil(t, result.MostReps.Reps)
	assert.Equal(t, 10, *result.MostReps.Reps)

	// Best volume set: 80 kg × 10 = 800 (vs 100×5 = 500).
	require.NotNil(t, result.BestVolumeSet)
	require.NotNil(t, result.BestVolumeSet.ValueKg)
	assert.Equal(t, 800.0, *result.BestVolumeSet.ValueKg)

	// Epley 1RM: max(100×(1+5/30)=116.67, 80×(1+10/30)=106.67) = 116.67.
	require.NotNil(t, result.EstimatedOneRepMaxKg)
	assert.Equal(t, 116.67, *result.EstimatedOneRepMaxKg)

	// Session volume: 100×5 + 80×10 = 1300.
	require.Len(t, result.VolumeSeries, 1)
	assert.Equal(t, 1300.0, result.VolumeSeries[0].TotalVolumeKg)
	require.NotNil(t, result.VolumeSeries[0].TopSetLoadKg)
	assert.Equal(t, 100.0, *result.VolumeSeries[0].TopSetLoadKg)
}

func TestGetSelfExerciseStats_EmptyRange(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{sets: []repositories.ClientSetRow{}},
		current:        &currentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount}},
		logger:         &testLogger{},
	}

	result, err := svc.GetSelfExerciseStats(context.Background(), uuid.New(), nil, nil, "en")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 0, result.TotalSessions)
	assert.Nil(t, result.HeaviestLoad)
	assert.Nil(t, result.EstimatedOneRepMaxKg)
	assert.NotNil(t, result.VolumeSeries)
	assert.Len(t, result.VolumeSeries, 0)
}

func TestGetClientExerciseHistory_TrainerWithContract(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	templateID := uuid.New()
	ts := time.Date(2026, 5, 29, 9, 0, 0, 0, time.UTC)

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			sets: []repositories.ClientSetRow{
				{
					WorkoutID:          uuid.New(),
					WorkoutTitle:       "Push Day",
					WorkoutStartAt:     ts,
					WorkoutCreatedAt:   ts,
					ExerciseID:         uuid.New(),
					ExerciseTemplateID: templateID,
					SetIndex:           1,
				},
			},
		},
		contractRepo: &trainingContractRepoStub{hasContract: true},
		current:      &currentUserStub{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		logger:       &testLogger{},
	}

	result, err := svc.GetClientExerciseHistory(context.Background(), clientID, templateID, nil, nil, 0)
	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "Push Day", result[0].WorkoutTitle)
}

func TestGetClientExerciseStats_TrainerWithoutContractForbidden(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: false},
		current:        &currentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}},
		logger:         &testLogger{},
	}

	_, err := svc.GetClientExerciseStats(context.Background(), uuid.New(), uuid.New(), nil, nil, "en")
	require.Error(t, err)
}
