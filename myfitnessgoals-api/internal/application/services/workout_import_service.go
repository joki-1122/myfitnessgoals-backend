package services

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const csvTimeLayout = "Jan 2, 2006, 3:04 PM"

// csvDefaultTimezone applies when the client sends no timezone. CSV exports (e.g. Hevy)
// hold local wall-clock times with no offset, and most users train in Croatia.
const csvDefaultTimezone = "Europe/Zagreb"

type WorkoutImportService struct {
	workoutRepo          repositories.WorkoutRepository
	exerciseTemplateRepo repositories.ExerciseTemplateRepository
	personalRecordRepo   repositories.PersonalRecordRepository
	notificationSvc      interfaces.NotificationService
	dashboardCache       interfaces.DashboardCache
	current              interfaces.CurrentUserService
	logger               logging.UnifiedLogger
}

var _ interfaces.WorkoutImportService = (*WorkoutImportService)(nil)

func NewWorkoutImportService(
	workoutRepo repositories.WorkoutRepository,
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	personalRecordRepo repositories.PersonalRecordRepository,
	notificationSvc interfaces.NotificationService,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *WorkoutImportService {
	return &WorkoutImportService{
		workoutRepo:          workoutRepo,
		exerciseTemplateRepo: exerciseTemplateRepo,
		personalRecordRepo:   personalRecordRepo,
		notificationSvc:      notificationSvc,
		dashboardCache:       dashboardCache,
		current:              current,
		logger:               logger,
	}
}

type parsedExercise struct {
	title string
	notes string
	sets  []parsedSet
}

type parsedSet struct {
	index           int
	setType         string
	weightKg        *float64
	reps            *int
	distanceKm      *float64
	durationSeconds *int
	rpe             *int
}

type parsedWorkout struct {
	title     string
	rawStart  string // start time exactly as written in the CSV, for error reporting
	startTime time.Time
	endTime   time.Time
	// legacyStartTime is the CSV wall-clock time read as UTC, which is how imports were
	// stored before #336. Matching on it keeps re-imports of old CSVs from duplicating.
	legacyStartTime time.Time
	description     string
	exerciseOrder   []string // insertion-ordered unique exercise titles
	exercises       map[string]*parsedExercise
}

func (pw *parsedWorkout) addSet(exerciseTitle, exerciseNotes string, set parsedSet) {
	if _, exists := pw.exercises[exerciseTitle]; !exists {
		pw.exerciseOrder = append(pw.exerciseOrder, exerciseTitle)
		pw.exercises[exerciseTitle] = &parsedExercise{title: exerciseTitle, notes: exerciseNotes}
	}
	pw.exercises[exerciseTitle].sets = append(pw.exercises[exerciseTitle].sets, set)
}

func (s *WorkoutImportService) ImportFromCSV(ctx context.Context, r io.Reader, exerciseMappings map[string]uuid.UUID, timezone string, dryRun bool) (*dtos.WorkoutImportResultDto, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user for CSV import", err)
		return nil, err
	}

	loc, err := resolveImportLocation(timezone)
	if err != nil {
		return nil, err
	}

	// Phase 1: parse CSV into ordered workout groups
	workouts, err := parseCSV(r, loc)
	if err != nil {
		return nil, err
	}

	if len(workouts) == 0 {
		return &dtos.WorkoutImportResultDto{Errors: []dtos.WorkoutImportErrorDto{}}, nil
	}

	// Phase 2: batch template lookup
	uniqueNames := collectUniqueExerciseNames(workouts)
	templateMap, err := s.exerciseTemplateRepo.FindByNamesEn(ctx, uniqueNames, user.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to look up exercise templates during CSV import", zap.Error(err))
		return nil, err
	}

	// Validate and apply manual mappings
	if len(exerciseMappings) > 0 {
		ids := make([]uuid.UUID, 0, len(exerciseMappings))
		for _, id := range exerciseMappings {
			ids = append(ids, id)
		}
		byId, err := s.exerciseTemplateRepo.FindByIds(ctx, ids)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to validate exercise mapping template IDs", zap.Error(err))
			return nil, err
		}
		for csvName, templateId := range exerciseMappings {
			if t, ok := byId[templateId]; ok {
				templateMap[strings.ToLower(csvName)] = t
			}
			// unknown IDs are silently dropped — affected workouts will fail with "template not found"
		}
	}

	// Phase 3: duplicate check, against both the correct and the pre-#336 (UTC) start time
	startTimes := make([]time.Time, 0, len(workouts)*2)
	for _, pw := range workouts {
		startTimes = append(startTimes, pw.startTime)
		if !pw.legacyStartTime.Equal(pw.startTime) {
			startTimes = append(startTimes, pw.legacyStartTime)
		}
	}
	existsMap, err := s.workoutRepo.ExistsByUserAndStartTime(ctx, user.Id, startTimes)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check duplicate workouts during CSV import", zap.Error(err))
		return nil, err
	}

	// Phase 4: build and validate entities
	var (
		validBatch        []*entities.Workout
		importErrors      []dtos.WorkoutImportErrorDto
		skippedDuplicates int
	)

	for _, pw := range workouts {
		if existsMap[pw.startTime.UTC()] || existsMap[pw.legacyStartTime] {
			skippedDuplicates++
			continue
		}

		workout, importErr := s.buildWorkout(pw, user.Id, templateMap)
		if importErr != "" {
			importErrors = append(importErrors, dtos.WorkoutImportErrorDto{
				WorkoutTitle: pw.title,
				StartTime:    pw.rawStart,
				Error:        importErr,
			})
			continue
		}
		validBatch = append(validBatch, workout)
	}

	// Phase 5: bulk insert (skipped in dry run)
	if !dryRun && len(validBatch) > 0 {
		if err := s.workoutRepo.BulkCreateWorkouts(ctx, validBatch); err != nil {
			s.logger.ErrorContext(ctx, "Failed to bulk create workouts from CSV import",
				zap.Int("count", len(validBatch)),
				zap.Error(err))
			return nil, err
		}

		// Phase 6: single sync notification
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncWorkouts)

		// Phase 7: personal-record detection, mirroring WorkoutService.Create's
		// best-effort detectAndPersonalRecords so imported history isn't silently
		// excluded from PR tracking (bulk import used to skip this entirely).
		s.detectPersonalRecordsForBatch(ctx, user.Id, validBatch)
	}

	if importErrors == nil {
		importErrors = []dtos.WorkoutImportErrorDto{}
	}

	s.logger.InfoContext(ctx, "CSV workout import completed",
		zap.Bool("dry_run", dryRun),
		zap.Int("total", len(workouts)),
		zap.Int("imported", len(validBatch)),
		zap.Int("skipped_duplicates", skippedDuplicates),
		zap.Int("failed", len(importErrors)))

	return &dtos.WorkoutImportResultDto{
		TotalWorkouts:     len(workouts),
		Imported:          len(validBatch),
		SkippedDuplicates: skippedDuplicates,
		Failed:            len(importErrors),
		Errors:            importErrors,
	}, nil
}

// detectPersonalRecordsForBatch runs the same detection used for a single
// live-logged workout (detectNewPersonalRecords) across every workout in an
// import batch. Workouts are processed oldest-first so a later import in the
// same CSV correctly compares against a record set earlier in that same
// batch, not just what existed before the import. Best-effort: failures are
// logged, never fail the import (matching WorkoutService.Create's convention).
func (s *WorkoutImportService) detectPersonalRecordsForBatch(ctx context.Context, userId uuid.UUID, workouts []*entities.Workout) {
	templateIds := make([]uuid.UUID, 0, len(workouts))
	seen := make(map[uuid.UUID]bool)
	for _, w := range workouts {
		for i := range w.Exercises {
			templateId := w.Exercises[i].ExerciseTemplateId
			if !seen[templateId] {
				seen[templateId] = true
				templateIds = append(templateIds, templateId)
			}
		}
	}
	if len(templateIds) == 0 {
		return
	}

	templates, err := s.exerciseTemplateRepo.FindByIds(ctx, templateIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to fetch exercise templates for import personal record detection", zap.Error(err))
		return
	}

	currentBests, err := s.personalRecordRepo.GetCurrentBests(ctx, userId, templateIds)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to fetch current personal records for import detection", zap.Error(err))
		return
	}

	sorted := make([]*entities.Workout, len(workouts))
	copy(sorted, workouts)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].StartTime.Before(sorted[j].StartTime) })

	var allNewRecords []*entities.PersonalRecord
	for _, w := range sorted {
		newRecords := detectNewPersonalRecords(userId, w, templates, currentBests, false)
		if len(newRecords) == 0 {
			continue
		}
		allNewRecords = append(allNewRecords, newRecords...)
		for _, r := range newRecords {
			currentBests = upsertBestRecord(currentBests, r)
		}
	}
	if len(allNewRecords) == 0 {
		return
	}

	if err := s.personalRecordRepo.CreateMany(ctx, allNewRecords); err != nil {
		s.logger.WarnContext(ctx, "Failed to persist personal records detected during import",
			zap.Int("count", len(allNewRecords)), zap.Error(err))
		return
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{userId}, SyncPersonalRecords)
}

// upsertBestRecord replaces the current best for record.ExerciseTemplateId +
// record.RecordType with record, or appends it if there was no prior best,
// so a subsequent, later-dated workout in the same batch compares against it.
func upsertBestRecord(bests []entities.PersonalRecord, record *entities.PersonalRecord) []entities.PersonalRecord {
	for i := range bests {
		if bests[i].ExerciseTemplateId == record.ExerciseTemplateId && bests[i].RecordType == record.RecordType {
			bests[i] = *record
			return bests
		}
	}
	return append(bests, *record)
}

func (s *WorkoutImportService) buildWorkout(pw *parsedWorkout, userId uuid.UUID, templateMap map[string]*entities.ExerciseTemplate) (workout *entities.Workout, importErr string) {
	// Pre-check: collect ALL missing templates before building anything
	var missing []string
	for _, exerciseTitle := range pw.exerciseOrder {
		if _, ok := templateMap[strings.ToLower(exerciseTitle)]; !ok {
			missing = append(missing, "'"+exerciseTitle+"'")
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Sprintf("exercise templates not found: %s", strings.Join(missing, ", "))
	}

	exerciseCmds := make([]commands.CreateExerciseCommand, 0, len(pw.exerciseOrder))

	for exerciseIdx, exerciseTitle := range pw.exerciseOrder {
		pe := pw.exercises[exerciseTitle]
		template := templateMap[strings.ToLower(exerciseTitle)]

		setCmds := make([]commands.CreateSetCommand, 0, len(pe.sets))
		for _, ps := range pe.sets {
			setType, err := valueobjects.NewSetType(normalizeCSVSetType(ps.setType))
			if err != nil {
				return nil, fmt.Sprintf("invalid set type '%s' for exercise '%s'", ps.setType, exerciseTitle)
			}

			cmd := commands.CreateSetCommand{
				Index: ps.index,
				Type:  string(setType),
			}

			if ps.weightKg != nil {
				grams := int(*ps.weightKg * 1000)
				cmd.LoadGrams = &grams
			}
			if ps.reps != nil {
				cmd.Reps = ps.reps
			}
			if ps.distanceKm != nil {
				mm := int(*ps.distanceKm * 1_000_000)
				cmd.DistanceMillimeters = &mm
			}
			if ps.durationSeconds != nil {
				cmd.DurationSeconds = ps.durationSeconds
			}
			if ps.rpe != nil {
				cmd.RPE = ps.rpe
			}

			setCmds = append(setCmds, cmd)
		}

		exerciseCmds = append(exerciseCmds, commands.CreateExerciseCommand{
			Index:              exerciseIdx,
			Title:              pe.title,
			Notes:              pe.notes,
			ExerciseTemplateId: template.Id,
			Sets:               setCmds,
		})
	}

	description := pw.description
	if description == "" {
		description = " "
	}
	workout, err := entities.NewWorkout(pw.title, description, userId, nil, pw.startTime, pw.endTime, exerciseCmds)
	if err != nil {
		return nil, err.Error()
	}
	return workout, ""
}

// resolveImportLocation returns the timezone the CSV's wall-clock times were recorded in.
func resolveImportLocation(timezone string) (*time.Location, error) {
	name := strings.TrimSpace(timezone)
	if name == "" {
		name = csvDefaultTimezone
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, apperrors.NewValidationError(
			apperrors.ErrInvalidRequestFormat,
			"invalid_import_timezone",
			map[string]interface{}{"timezone": timezone},
		)
	}
	return loc, nil
}

// parseCSVTime reads a CSV wall-clock time in loc and returns it as UTC, plus the
// pre-#336 interpretation (same wall clock taken as UTC) for duplicate detection.
func parseCSVTime(value string, loc *time.Location) (correct, legacy time.Time, err error) {
	local, err := time.ParseInLocation(csvTimeLayout, value, loc)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	legacy = time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), local.Second(), 0, time.UTC)
	return local.UTC(), legacy, nil
}

func parseCSV(r io.Reader, loc *time.Location) ([]*parsedWorkout, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true

	// skip header
	if _, err := reader.Read(); err != nil {
		if err == io.EOF {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	var (
		workoutOrder []string // ordered unique keys
		workoutMap   = make(map[string]*parsedWorkout)
	)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV row: %w", err)
		}
		if len(record) < 14 {
			continue
		}

		title := strings.TrimSpace(record[0])
		startStr := strings.TrimSpace(record[1])
		endStr := strings.TrimSpace(record[2])
		description := strings.TrimSpace(record[3])
		exerciseTitle := strings.TrimSpace(record[4])
		exerciseNotes := strings.TrimSpace(record[6])
		setIndexStr := strings.TrimSpace(record[7])
		setTypeStr := strings.TrimSpace(record[8])

		if title == "" || startStr == "" || endStr == "" || exerciseTitle == "" {
			continue
		}

		startTime, legacyStartTime, err := parseCSVTime(startStr, loc)
		if err != nil {
			continue
		}
		endTime, _, err := parseCSVTime(endStr, loc)
		if err != nil {
			continue
		}

		setIndex, err := strconv.Atoi(setIndexStr)
		if err != nil {
			continue
		}

		key := fmt.Sprintf("%s|%s|%s", title, startStr, endStr)
		if _, exists := workoutMap[key]; !exists {
			workoutMap[key] = &parsedWorkout{
				title:           title,
				rawStart:        startStr,
				startTime:       startTime,
				endTime:         endTime,
				legacyStartTime: legacyStartTime,
				description:     description,
				exercises:       make(map[string]*parsedExercise),
			}
			workoutOrder = append(workoutOrder, key)
		}

		set := parsedSet{
			index:   setIndex,
			setType: setTypeStr,
		}

		if v := strings.TrimSpace(record[9]); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				set.weightKg = &f
			}
		}
		if v := strings.TrimSpace(record[10]); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				set.reps = &i
			}
		}
		if v := strings.TrimSpace(record[11]); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				set.distanceKm = &f
			}
		}
		if v := strings.TrimSpace(record[12]); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				set.durationSeconds = &i
			}
		}
		if v := strings.TrimSpace(record[13]); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				set.rpe = &i
			}
		}

		workoutMap[key].addSet(exerciseTitle, exerciseNotes, set)
	}

	result := make([]*parsedWorkout, 0, len(workoutOrder))
	for _, key := range workoutOrder {
		result = append(result, workoutMap[key])
	}
	return result, nil
}

func normalizeCSVSetType(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "warmup", "warm-up":
		return "Warm up"
	case "normal":
		return "Normal"
	case "failure":
		return "Failure"
	case "drop", "dropset", "drop set", "drop-set":
		return "Drop"
	default:
		return s
	}
}

func collectUniqueExerciseNames(workouts []*parsedWorkout) []string {
	seen := make(map[string]bool)
	var names []string
	for _, pw := range workouts {
		for _, title := range pw.exerciseOrder {
			lower := strings.ToLower(title)
			if !seen[lower] {
				seen[lower] = true
				names = append(names, title)
			}
		}
	}
	return names
}
