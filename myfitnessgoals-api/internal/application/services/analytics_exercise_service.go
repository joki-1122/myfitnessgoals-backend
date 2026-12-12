package services

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/application/dtos"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
)

// GetSelfExerciseHistory returns the per-session history for a single exercise
// for the authenticated user (client or trainer — both train).
func (s *AnalyticsService) GetSelfExerciseHistory(ctx context.Context, exerciseTemplateID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ExerciseHistorySessionDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}
	return s.buildExerciseHistory(ctx, user.Id, nil, exerciseTemplateID, from, to, limit)
}

// GetClientExerciseHistory returns the per-session history for a single exercise
// for one of the requesting trainer's clients.
func (s *AnalyticsService) GetClientExerciseHistory(ctx context.Context, clientID, exerciseTemplateID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ExerciseHistorySessionDTO, error) {
	trainerID, err := s.authorizeTrainerForClient(ctx, clientID)
	if err != nil {
		return nil, err
	}
	return s.buildExerciseHistory(ctx, clientID, &trainerID, exerciseTemplateID, from, to, limit)
}

// GetSelfExerciseStats returns PR / estimated 1RM / volume stats for a single
// exercise for the authenticated user (client or trainer).
func (s *AnalyticsService) GetSelfExerciseStats(ctx context.Context, exerciseTemplateID uuid.UUID, from, to *time.Time, lang string) (*dtos.ExerciseStatsDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}
	return s.buildExerciseStats(ctx, user.Id, nil, exerciseTemplateID, from, to, lang)
}

// GetClientExerciseStats returns PR / estimated 1RM / volume stats for a single
// exercise for one of the requesting trainer's clients.
func (s *AnalyticsService) GetClientExerciseStats(ctx context.Context, clientID, exerciseTemplateID uuid.UUID, from, to *time.Time, lang string) (*dtos.ExerciseStatsDTO, error) {
	trainerID, err := s.authorizeTrainerForClient(ctx, clientID)
	if err != nil {
		return nil, err
	}
	return s.buildExerciseStats(ctx, clientID, &trainerID, exerciseTemplateID, from, to, lang)
}

func (s *AnalyticsService) buildExerciseHistory(
	ctx context.Context,
	userID uuid.UUID,
	trainerID *uuid.UUID,
	exerciseTemplateID uuid.UUID,
	fromParam, toParam *time.Time,
	limit int,
) ([]dtos.ExerciseHistorySessionDTO, error) {
	if exerciseTemplateID == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidUUID, "invalid_analytics_exercise_id", nil)
	}

	from, to, err := normalizeAnalyticsRange(fromParam, toParam)
	if err != nil {
		return nil, err
	}

	rows, err := s.analyticsRepo.GetClientSetRows(ctx, userID, trainerID, from, to, []uuid.UUID{exerciseTemplateID})
	if err != nil {
		return nil, err
	}

	return buildExerciseHistorySessions(rows, limit), nil
}

func (s *AnalyticsService) buildExerciseStats(
	ctx context.Context,
	userID uuid.UUID,
	trainerID *uuid.UUID,
	exerciseTemplateID uuid.UUID,
	fromParam, toParam *time.Time,
	lang string,
) (*dtos.ExerciseStatsDTO, error) {
	if exerciseTemplateID == uuid.Nil {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidUUID, "invalid_analytics_exercise_id", nil)
	}

	from, to, err := normalizeAnalyticsRange(fromParam, toParam)
	if err != nil {
		return nil, err
	}

	rows, err := s.analyticsRepo.GetClientSetRows(ctx, userID, trainerID, from, to, []uuid.UUID{exerciseTemplateID})
	if err != nil {
		return nil, err
	}

	return buildExerciseStatsDTO(exerciseTemplateID, rows, from, to, lang), nil
}

// buildExerciseHistorySessions groups set rows into one entry per exercise
// instance (an exercise inside a workout), newest first. Grouping by exercise
// instance — not by workout — keeps repeated occurrences of the same exercise in
// one session as distinct history entries, matching the mobile history list.
func buildExerciseHistorySessions(rows []repositories.ClientSetRow, limit int) []dtos.ExerciseHistorySessionDTO {
	order := make([]uuid.UUID, 0)
	byExercise := make(map[uuid.UUID]*dtos.ExerciseHistorySessionDTO)

	for i := range rows {
		row := rows[i]
		session, ok := byExercise[row.ExerciseID]
		if !ok {
			session = &dtos.ExerciseHistorySessionDTO{
				ExerciseID:   row.ExerciseID.String(),
				WorkoutID:    row.WorkoutID.String(),
				WorkoutTitle: row.WorkoutTitle,
				PerformedAt:  setTimeForAggregation(&row).UTC(),
				Sets:         []dtos.ExerciseHistorySetDTO{},
			}
			byExercise[row.ExerciseID] = session
			order = append(order, row.ExerciseID)
		}
		session.Sets = append(session.Sets, dtos.ExerciseHistorySetDTO{
			Index:              row.SetIndex,
			Type:               row.SetType,
			LoadKg:             setLoadKg(row.LoadInGrams),
			Reps:               cloneInt(row.Reps),
			RPE:                cloneInt(row.RPE),
			DistanceKilometers: distanceKm(row.DistanceMillimeters),
			DurationSeconds:    cloneInt(row.DurationSeconds),
		})
	}

	sessions := make([]dtos.ExerciseHistorySessionDTO, 0, len(order))
	for _, id := range order {
		sessions = append(sessions, *byExercise[id])
	}

	sort.SliceStable(sessions, func(i, j int) bool {
		if sessions[i].PerformedAt.Equal(sessions[j].PerformedAt) {
			return sessions[i].ExerciseID > sessions[j].ExerciseID
		}
		return sessions[i].PerformedAt.After(sessions[j].PerformedAt)
	})

	if limit > 0 && len(sessions) > limit {
		sessions = sessions[:limit]
	}

	return sessions
}

func buildExerciseStatsDTO(templateID uuid.UUID, rows []repositories.ClientSetRow, from, to time.Time, lang string) *dtos.ExerciseStatsDTO {
	dto := &dtos.ExerciseStatsDTO{
		ExerciseTemplateID: templateID.String(),
		VolumeSeries:       []dtos.ExerciseVolumePointDTO{},
	}
	if !from.IsZero() {
		f := from.UTC()
		dto.From = &f
	}
	if !to.IsZero() {
		t := to.UTC()
		dto.To = &t
	}

	type sessionAgg struct {
		workoutID    uuid.UUID
		workoutTitle string
		performedAt  time.Time
		volume       float64
		topLoad      *float64
	}
	sessions := make(map[uuid.UUID]*sessionAgg)
	sessionOrder := make([]uuid.UUID, 0)

	for i := range rows {
		row := rows[i]
		if dto.ExerciseName == "" {
			dto.ExerciseName = localizedExerciseTemplateName(row.ExerciseTemplateName, row.ExerciseTemplateNameHr, lang)
		}
		dto.TotalSets++

		loadKg := setLoadKg(row.LoadInGrams)
		performedAt := setTimeForAggregation(&row).UTC()

		if loadKg != nil && (dto.HeaviestLoad == nil || *loadKg > derefFloat(dto.HeaviestLoad.ValueKg)) {
			dto.HeaviestLoad = newExercisePR(loadKg, row.Reps, performedAt, &row)
		}
		if row.Reps != nil && (dto.MostReps == nil || *row.Reps > derefInt(dto.MostReps.Reps)) {
			dto.MostReps = newExercisePR(loadKg, row.Reps, performedAt, &row)
		}

		if loadKg != nil && row.Reps != nil {
			volume := round2(*loadKg * float64(*row.Reps))
			if dto.BestVolumeSet == nil || volume > derefFloat(dto.BestVolumeSet.ValueKg) {
				dto.BestVolumeSet = newExercisePR(&volume, row.Reps, performedAt, &row)
			}

			estimated := epleyOneRepMax(*loadKg, *row.Reps)
			if dto.BestEstimatedOneRepMax == nil || estimated > derefFloat(dto.BestEstimatedOneRepMax.ValueKg) {
				dto.BestEstimatedOneRepMax = newExercisePR(&estimated, row.Reps, performedAt, &row)
				best := estimated
				dto.EstimatedOneRepMaxKg = &best
			}
		}

		sess, ok := sessions[row.WorkoutID]
		if !ok {
			sess = &sessionAgg{workoutID: row.WorkoutID, workoutTitle: row.WorkoutTitle, performedAt: performedAt}
			sessions[row.WorkoutID] = sess
			sessionOrder = append(sessionOrder, row.WorkoutID)
		}
		if loadKg != nil && row.Reps != nil {
			sess.volume += *loadKg * float64(*row.Reps)
		}
		if loadKg != nil && (sess.topLoad == nil || *loadKg > *sess.topLoad) {
			top := *loadKg
			sess.topLoad = &top
		}
	}

	dto.TotalSessions = len(sessionOrder)

	series := make([]dtos.ExerciseVolumePointDTO, 0, len(sessionOrder))
	for _, id := range sessionOrder {
		sess := sessions[id]
		series = append(series, dtos.ExerciseVolumePointDTO{
			WorkoutID:     sess.workoutID.String(),
			WorkoutTitle:  sess.workoutTitle,
			PerformedAt:   sess.performedAt,
			TotalVolumeKg: round2(sess.volume),
			TopSetLoadKg:  cloneFloat(sess.topLoad),
		})
	}
	sort.SliceStable(series, func(i, j int) bool {
		if series[i].PerformedAt.Equal(series[j].PerformedAt) {
			return series[i].WorkoutID > series[j].WorkoutID
		}
		return series[i].PerformedAt.After(series[j].PerformedAt)
	})
	dto.VolumeSeries = series

	return dto
}

// epleyOneRepMax estimates a one-rep max from a working set using the Epley formula.
func epleyOneRepMax(loadKg float64, reps int) float64 {
	if reps <= 1 {
		return round2(loadKg)
	}
	return round2(loadKg * (1 + float64(reps)/30.0))
}

func newExercisePR(valueKg *float64, reps *int, occurredAt time.Time, row *repositories.ClientSetRow) *dtos.ExercisePersonalRecordDTO {
	at := occurredAt
	return &dtos.ExercisePersonalRecordDTO{
		ValueKg:      cloneFloat(valueKg),
		Reps:         cloneInt(reps),
		OccurredAt:   &at,
		WorkoutID:    row.WorkoutID.String(),
		WorkoutTitle: row.WorkoutTitle,
	}
}

func distanceKm(millimeters *int) *float64 {
	if millimeters == nil {
		return nil
	}
	km := round2(float64(*millimeters) / 1000000.0)
	return &km
}

func derefFloat(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}
