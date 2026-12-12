package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
)

// --- Import-specific stubs ---

type importWorkoutRepoStub struct {
	bulkCreateErr   error
	existsMap       map[time.Time]bool
	existsErr       error
	lastBulkCreated []*entities.Workout
}

func (r *importWorkoutRepoStub) CreateWorkout(_ context.Context, _ *entities.Workout) error {
	return nil
}

func (r *importWorkoutRepoStub) CreateWorkoutAndCompleteSession(_ context.Context, _ *entities.Workout, _ *entities.ScheduledSession) error {
	return nil
}

func (r *importWorkoutRepoStub) BulkCreateWorkouts(_ context.Context, workouts []*entities.Workout) error {
	r.lastBulkCreated = workouts
	return r.bulkCreateErr
}

func (r *importWorkoutRepoStub) ExistsByUserAndStartTime(_ context.Context, _ uuid.UUID, _ []time.Time) (map[time.Time]bool, error) {
	if r.existsErr != nil {
		return nil, r.existsErr
	}
	if r.existsMap != nil {
		return r.existsMap, nil
	}
	return map[time.Time]bool{}, nil
}

func (r *importWorkoutRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.Workout, error) {
	return nil, nil
}

func (r *importWorkoutRepoStub) GetWorkout(_ context.Context, _ uuid.UUID) (*entities.Workout, error) {
	return nil, nil
}

func (r *importWorkoutRepoStub) UpdateWorkout(_ context.Context, _ *entities.Workout) error {
	return nil
}

func (r *importWorkoutRepoStub) DeleteWorkout(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

func (r *importWorkoutRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _, _ int, _ string, _, _ *time.Time) ([]entities.Workout, int64, error) {
	return nil, 0, nil
}

func (r *importWorkoutRepoStub) GetLastByRoutineAndUser(_ context.Context, _, _ uuid.UUID) (*entities.Workout, error) {
	return nil, nil
}

type importTemplateRepoStub struct {
	templateMap map[string]*entities.ExerciseTemplate
	findErr     error
}

func (r *importTemplateRepoStub) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.templateMap != nil {
		return r.templateMap, nil
	}
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (r *importTemplateRepoStub) FindByIds(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	result := make(map[uuid.UUID]*entities.ExerciseTemplate)
	for _, id := range ids {
		// check templateMap values first
		found := false
		for _, t := range r.templateMap {
			if t.Id == id {
				result[id] = t
				found = true
				break
			}
		}
		// if not in templateMap, return a minimal template (simulates "ID exists in DB")
		if !found {
			result[id] = &entities.ExerciseTemplate{Id: id}
		}
	}
	return result, nil
}

func (r *importTemplateRepoStub) CreateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (r *importTemplateRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, error) {
	return nil, nil
}

func (r *importTemplateRepoStub) GetTemplate(_ context.Context, _ uuid.UUID) (*entities.ExerciseTemplate, error) {
	return nil, nil
}

func (r *importTemplateRepoStub) UpdateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (r *importTemplateRepoStub) UpdateTemplateImage(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (r *importTemplateRepoStub) DeleteTemplate(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *importTemplateRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (r *importTemplateRepoStub) GetPaginatedAdmin(_ context.Context, _, _ int, _, _, _ string) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

// --- Helpers ---

func makeImportService(workoutRepo *importWorkoutRepoStub, templateRepo *importTemplateRepoStub, userId uuid.UUID) *WorkoutImportService {
	notif := &notifServiceStub{}
	cache := &noopDashboardCache{}
	currentUser := &workoutCurrentUserStub{
		user: &shared.CurrentUser{Id: userId, Type: "client"},
	}
	return NewWorkoutImportService(workoutRepo, templateRepo, &noopPersonalRecordRepo{}, notif, cache, currentUser, &testLogger{})
}

func makeTemplate(id uuid.UUID, nameEn string) *entities.ExerciseTemplate {
	return &entities.ExerciseTemplate{Id: id, NameEn: nameEn}
}

// buildCSV constructs a minimal valid CSV with the given workouts.
// workoutRows: each element is []string{title, startTime, endTime, desc, exerciseTitle, exerciseNotes, setIndex, setType, weightKg, reps, distKm, durSecs, rpe}
func buildCSV(workoutRows [][]string) string {
	var sb strings.Builder
	sb.WriteString(`"title","start_time","end_time","description","exercise_title","superset_id","exercise_notes","set_index","set_type","weight_kg","reps","distance_km","duration_seconds","rpe"`)
	sb.WriteString("\n")
	for _, row := range workoutRows {
		for i, v := range row {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(`"`)
			sb.WriteString(v)
			sb.WriteString(`"`)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

const (
	testStart1 = "Apr 27, 2026, 4:44 PM"
	testEnd1   = "Apr 27, 2026, 6:11 PM"
	testStart2 = "Apr 24, 2026, 4:29 PM"
	testEnd2   = "Apr 24, 2026, 5:33 PM"
	testStart3 = "Apr 21, 2026, 5:07 PM"
	testEnd3   = "Apr 21, 2026, 5:51 PM"
)

// --- Tests ---

func TestImportFromCSV_Success(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "1", "normal", "90", "6", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.TotalWorkouts)
	assert.Equal(t, 1, result.Imported)
	assert.Equal(t, 0, result.Failed)
	assert.Equal(t, 0, result.SkippedDuplicates)
	assert.Len(t, result.Errors, 0)
	require.Len(t, workoutRepo.lastBulkCreated, 1)
}

func TestImportFromCSV_MultipleWorkouts(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
			"pull up":               makeTemplate(uuid.New(), "Pull Up"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
		{"Upper 2", testStart2, testEnd2, "", "Pull Up", "", "", "0", "normal", "", "10", "", "", ""},
		{"Lower 1", testStart3, testEnd3, "", "Bench Press (Barbell)", "", "", "0", "warmup", "60", "10", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 3, result.TotalWorkouts)
	assert.Equal(t, 3, result.Imported)
	assert.Equal(t, 0, result.Failed)
}

func TestImportFromCSV_SkipsDuplicates(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	startTime, _ := time.Parse(csvTimeLayout, testStart1)
	startTime = startTime.UTC()

	workoutRepo := &importWorkoutRepoStub{
		existsMap: map[time.Time]bool{startTime: true},
	}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
		{"Upper 2", testStart2, testEnd2, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 2, result.TotalWorkouts)
	assert.Equal(t, 1, result.Imported)
	assert.Equal(t, 1, result.SkippedDuplicates)
	assert.Equal(t, 0, result.Failed)
}

func TestImportFromCSV_UnknownTemplate(t *testing.T) {
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{}, // no templates
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.TotalWorkouts)
	assert.Equal(t, 0, result.Imported)
	assert.Equal(t, 1, result.Failed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0].Error, "Bench Press (Barbell)")
}

func TestImportFromCSV_PartialSuccess(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	startTime1, _ := time.Parse(csvTimeLayout, testStart1)
	startTime1 = startTime1.UTC()

	workoutRepo := &importWorkoutRepoStub{
		existsMap: map[time.Time]bool{startTime1: true}, // Upper 1 is a duplicate
	}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
			// "Pull Up" is missing — Upper 3 will fail
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		// Upper 1 — duplicate
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
		// Upper 2 — unknown template
		{"Upper 2", testStart2, testEnd2, "", "Pull Up", "", "", "0", "normal", "", "10", "", "", ""},
		// Lower 1 — valid
		{"Lower 1", testStart3, testEnd3, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 3, result.TotalWorkouts)
	assert.Equal(t, 1, result.Imported)
	assert.Equal(t, 1, result.SkippedDuplicates)
	assert.Equal(t, 1, result.Failed)
}

func TestImportFromCSV_InvalidSetType(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "invalid_type", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Imported)
	assert.Equal(t, 1, result.Failed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0].Error, "invalid set type")
}

func TestImportFromCSV_EmptyCSV(t *testing.T) {
	userId := uuid.New()
	svc := makeImportService(&importWorkoutRepoStub{}, &importTemplateRepoStub{}, userId)

	csv := `"title","start_time","end_time","description","exercise_title","superset_id","exercise_notes","set_index","set_type","weight_kg","reps","distance_km","duration_seconds","rpe"` + "\n"

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	assert.Equal(t, 0, result.TotalWorkouts)
	assert.Equal(t, 0, result.Imported)
}

func TestImportFromCSV_MalformedCSV(t *testing.T) {
	userId := uuid.New()
	svc := makeImportService(&importWorkoutRepoStub{}, &importTemplateRepoStub{}, userId)

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader("not,a,valid\ncsv\"broken"), nil, "", false)
	// Malformed CSV that causes a parse error after header — rows with too few columns are skipped, so this may not error
	// The important assertion is that no panic occurs
	_ = result
	_ = err
}

func TestImportFromCSV_BulkInsertFailure(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{
		bulkCreateErr: errors.New("db connection lost"),
	}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestImportFromCSV_WeightConversion(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	// weight_kg = 60 → LoadInGrams should be 60000
	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "60", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	require.Equal(t, 1, result.Imported)
	require.Len(t, workoutRepo.lastBulkCreated, 1)

	workout := workoutRepo.lastBulkCreated[0]
	require.Len(t, workout.Exercises, 1)
	require.Len(t, workout.Exercises[0].Sets, 1)

	set := workout.Exercises[0].Sets[0]
	require.NotNil(t, set.LoadInGrams)
	assert.Equal(t, 60000, int(*set.LoadInGrams))
}

func TestImportFromCSV_DistanceConversion(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"running": makeTemplate(templateId, "Running"),
		},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	// distance_km = 1.5 → DistanceInMillimeters should be 1500000
	csv := buildCSV([][]string{
		{"Cardio", testStart1, testEnd1, "", "Running", "", "", "0", "normal", "", "", "1.5", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)
	require.NoError(t, err)
	require.Equal(t, 1, result.Imported)

	set := workoutRepo.lastBulkCreated[0].Exercises[0].Sets[0]
	require.NotNil(t, set.DistanceInMillimeters)
	assert.Equal(t, 1500000, int(*set.DistanceInMillimeters))
}

func TestImportFromCSV_SyncNotificationFired(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}
	notif := &notifServiceStub{}
	cache := &noopDashboardCache{}
	currentUser := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId}}

	svc := NewWorkoutImportService(workoutRepo, templateRepo, &noopPersonalRecordRepo{}, notif, cache, currentUser, &testLogger{})

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	_, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)

	require.NoError(t, err)
	assert.True(t, notif.silentSyncCalled)
	assert.Contains(t, notif.syncTargets, SyncWorkouts)
}

func TestImportFromCSV_DryRun_NoDBWrites(t *testing.T) {
	templateId := uuid.New()
	userId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(templateId, "Bench Press (Barbell)"),
		},
	}
	notif := &notifServiceStub{}
	cache := &noopDashboardCache{}
	currentUser := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId}}

	svc := NewWorkoutImportService(workoutRepo, templateRepo, &noopPersonalRecordRepo{}, notif, cache, currentUser, &testLogger{})

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
		{"Upper 2", testStart2, testEnd2, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", true)

	require.NoError(t, err)
	// Validation result is accurate
	assert.Equal(t, 2, result.TotalWorkouts)
	assert.Equal(t, 2, result.Imported)
	assert.Equal(t, 0, result.Failed)
	// No DB writes
	assert.Nil(t, workoutRepo.lastBulkCreated)
	// No sync notification
	assert.False(t, notif.silentSyncCalled)
}

func TestImportFromCSV_ExerciseMappingOverridesAutoMatch(t *testing.T) {
	userId := uuid.New()
	mappedTemplateId := uuid.New()

	workoutRepo := &importWorkoutRepoStub{}
	// Auto-match returns nothing — template names don't match
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{},
	}

	svc := makeImportService(workoutRepo, templateRepo, userId)

	csv := buildCSV([][]string{
		{"Upper 1", testStart1, testEnd1, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	// User provides manual mapping: CSV name → our template ID
	mappings := map[string]uuid.UUID{
		"Bench Press (Barbell)": mappedTemplateId,
	}

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), mappings, "", false)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Imported)
	assert.Equal(t, 0, result.Failed)

	// Confirm the correct template ID was used
	require.Len(t, workoutRepo.lastBulkCreated, 1)
	require.Len(t, workoutRepo.lastBulkCreated[0].Exercises, 1)
	assert.Equal(t, mappedTemplateId, workoutRepo.lastBulkCreated[0].Exercises[0].ExerciseTemplateId)
}

// --- Timezone handling (#336) ---

func importOneWorkout(t *testing.T, start, end, timezone string) (*importWorkoutRepoStub, error) {
	t.Helper()
	workoutRepo := &importWorkoutRepoStub{}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(uuid.New(), "Bench Press (Barbell)"),
		},
	}
	svc := makeImportService(workoutRepo, templateRepo, uuid.New())
	csv := buildCSV([][]string{
		{"Evening", start, end, "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})
	_, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, timezone, false)
	return workoutRepo, err
}

// CSV times are local wall-clock times. A late-evening workout must keep its calendar
// day instead of being stored as UTC and drifting into the next day (#336).
func TestImportFromCSV_ParsesTimesInUserTimezone(t *testing.T) {
	zagreb, err := time.LoadLocation("Europe/Zagreb")
	require.NoError(t, err)
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)

	tests := []struct {
		name      string
		timezone  string
		start     string
		end       string
		wantStart time.Time
		wantEnd   time.Time
		wantDay   time.Time // calendar day in the user's timezone
		loc       *time.Location
	}{
		{
			name:      "default is Europe/Zagreb, summer (CEST, UTC+2)",
			timezone:  "",
			start:     "Jun 13, 2026, 11:30 PM",
			end:       "Jun 14, 2026, 12:40 AM",
			wantStart: time.Date(2026, 6, 13, 21, 30, 0, 0, time.UTC),
			wantEnd:   time.Date(2026, 6, 13, 22, 40, 0, 0, time.UTC),
			wantDay:   time.Date(2026, 6, 13, 0, 0, 0, 0, zagreb),
			loc:       zagreb,
		},
		{
			name:      "explicit Europe/Zagreb, winter (CET, UTC+1)",
			timezone:  "Europe/Zagreb",
			start:     "Jan 13, 2026, 11:30 PM",
			end:       "Jan 14, 2026, 12:15 AM",
			wantStart: time.Date(2026, 1, 13, 22, 30, 0, 0, time.UTC),
			wantEnd:   time.Date(2026, 1, 13, 23, 15, 0, 0, time.UTC),
			wantDay:   time.Date(2026, 1, 13, 0, 0, 0, 0, zagreb),
			loc:       zagreb,
		},
		{
			name:      "other timezone from the client",
			timezone:  "America/New_York",
			start:     "Jun 13, 2026, 9:00 PM",
			end:       "Jun 13, 2026, 10:00 PM",
			wantStart: time.Date(2026, 6, 14, 1, 0, 0, 0, time.UTC),
			wantEnd:   time.Date(2026, 6, 14, 2, 0, 0, 0, time.UTC),
			wantDay:   time.Date(2026, 6, 13, 0, 0, 0, 0, newYork),
			loc:       newYork,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, err := importOneWorkout(t, tt.start, tt.end, tt.timezone)

			require.NoError(t, err)
			require.Len(t, repo.lastBulkCreated, 1)
			w := repo.lastBulkCreated[0]
			assert.True(t, tt.wantStart.Equal(w.StartTime), "start: want %s, got %s", tt.wantStart, w.StartTime)
			assert.True(t, tt.wantEnd.Equal(w.EndTime), "end: want %s, got %s", tt.wantEnd, w.EndTime)
			local := w.StartTime.In(tt.loc)
			assert.Equal(t, tt.wantDay.Day(), local.Day(), "workout must stay on its CSV calendar day")
		})
	}
}

func TestImportFromCSV_InvalidTimezone_ReturnsValidationErrorWithoutWrites(t *testing.T) {
	repo, err := importOneWorkout(t, testStart1, testEnd1, "Mars/Olympus")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_import_timezone")
	assert.Nil(t, repo.lastBulkCreated)
}

// Workouts imported before #336 were stored with the wall clock read as UTC. Re-importing
// the same CSV must skip them, not create a second copy two hours earlier.
func TestImportFromCSV_SkipsDuplicateStoredWithLegacyUTCTime(t *testing.T) {
	legacy := time.Date(2026, 6, 13, 23, 30, 0, 0, time.UTC) // "Jun 13, 2026, 11:30 PM" read as UTC
	workoutRepo := &importWorkoutRepoStub{existsMap: map[time.Time]bool{legacy: true}}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(uuid.New(), "Bench Press (Barbell)"),
		},
	}
	svc := makeImportService(workoutRepo, templateRepo, uuid.New())
	csv := buildCSV([][]string{
		{"Evening", "Jun 13, 2026, 11:30 PM", "Jun 14, 2026, 12:40 AM", "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "Europe/Zagreb", false)

	require.NoError(t, err)
	assert.Equal(t, 1, result.SkippedDuplicates)
	assert.Equal(t, 0, result.Imported)
	assert.Nil(t, workoutRepo.lastBulkCreated)
}

func TestImportFromCSV_SkipsDuplicateStoredWithCorrectTime(t *testing.T) {
	correct := time.Date(2026, 6, 13, 21, 30, 0, 0, time.UTC) // 11:30 PM CEST
	workoutRepo := &importWorkoutRepoStub{existsMap: map[time.Time]bool{correct: true}}
	templateRepo := &importTemplateRepoStub{
		templateMap: map[string]*entities.ExerciseTemplate{
			"bench press (barbell)": makeTemplate(uuid.New(), "Bench Press (Barbell)"),
		},
	}
	svc := makeImportService(workoutRepo, templateRepo, uuid.New())
	csv := buildCSV([][]string{
		{"Evening", "Jun 13, 2026, 11:30 PM", "Jun 14, 2026, 12:40 AM", "", "Bench Press (Barbell)", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)

	require.NoError(t, err)
	assert.Equal(t, 1, result.SkippedDuplicates)
}

// Error rows echo the start time exactly as the user's CSV wrote it, not a converted value.
func TestImportFromCSV_ErrorRowKeepsOriginalCSVStartTime(t *testing.T) {
	svc := makeImportService(&importWorkoutRepoStub{}, &importTemplateRepoStub{templateMap: map[string]*entities.ExerciseTemplate{}}, uuid.New())
	csv := buildCSV([][]string{
		{"Evening", "Jun 13, 2026, 11:30 PM", "Jun 14, 2026, 12:40 AM", "", "Unknown Lift", "", "", "0", "normal", "90", "8", "", "", ""},
	})

	result, err := svc.ImportFromCSV(context.Background(), strings.NewReader(csv), nil, "", false)

	require.NoError(t, err)
	require.Len(t, result.Errors, 1)
	assert.Equal(t, "Jun 13, 2026, 11:30 PM", result.Errors[0].StartTime)
}

func TestParseCSVTime_LegacyIsWallClockAsUTC(t *testing.T) {
	zagreb, err := time.LoadLocation("Europe/Zagreb")
	require.NoError(t, err)

	correct, legacy, err := parseCSVTime("Jun 13, 2026, 11:30 PM", zagreb)

	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 6, 13, 21, 30, 0, 0, time.UTC), correct)
	assert.Equal(t, time.Date(2026, 6, 13, 23, 30, 0, 0, time.UTC), legacy)
}
