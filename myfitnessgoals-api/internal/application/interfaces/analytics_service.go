package interfaces

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

// AnalyticsService provides coach-facing client analytics and client-facing self-reporting.
type AnalyticsService interface {
	GetClientTrends(ctx context.Context, cmd *commands.GetClientTrendsCommand) (*dtos.ClientTrendAnalyticsDTO, error)
	GetSelfTrends(ctx context.Context, cmd *commands.GetSelfTrendsCommand) (*dtos.SelfTrendAnalyticsDTO, error)
	GetSelfHistorySummary(ctx context.Context, cmd *commands.GetSelfHistorySummaryCommand) (*dtos.TrainingHistorySummaryDTO, error)
	GetClientHistorySummary(ctx context.Context, cmd *commands.GetClientHistorySummaryCommand) (*dtos.TrainingHistorySummaryDTO, error)
	GetSelfExerciseHistory(ctx context.Context, exerciseTemplateID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ExerciseHistorySessionDTO, error)
	GetClientExerciseHistory(ctx context.Context, clientID, exerciseTemplateID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ExerciseHistorySessionDTO, error)
	GetSelfExerciseStats(ctx context.Context, exerciseTemplateID uuid.UUID, from, to *time.Time, lang string) (*dtos.ExerciseStatsDTO, error)
	GetClientExerciseStats(ctx context.Context, clientID, exerciseTemplateID uuid.UUID, from, to *time.Time, lang string) (*dtos.ExerciseStatsDTO, error)
	AddClientBodyMeasurement(ctx context.Context, cmd *commands.CreateClientBodyMeasurementCommand) (*dtos.ClientBodyMeasurementDTO, error)
	ListClientBodyMeasurements(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ClientBodyMeasurementDTO, error)
	AddSelfBodyMeasurement(ctx context.Context, cmd *commands.CreateSelfBodyMeasurementCommand) (*dtos.ClientBodyMeasurementDTO, error)
	ListSelfBodyMeasurements(ctx context.Context, from, to *time.Time, limit int) ([]dtos.ClientBodyMeasurementDTO, error)
	AddClientReadinessEntry(ctx context.Context, cmd *commands.CreateClientReadinessEntryCommand) (*dtos.ClientReadinessEntryDTO, error)
	ListClientReadinessEntries(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ClientReadinessEntryDTO, error)
	ListClientReadinessEntriesLocalized(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int, lang string) ([]dtos.ClientReadinessEntryLocalizedDTO, error)
	AddSelfReadinessEntry(ctx context.Context, cmd *commands.CreateSelfReadinessEntryCommand) (*dtos.ClientReadinessEntryDTO, error)
	ListSelfReadinessEntries(ctx context.Context, from, to *time.Time, limit int) ([]dtos.ClientReadinessEntryDTO, error)
	ListSelfReadinessEntriesLocalized(ctx context.Context, from, to *time.Time, limit int, lang string) ([]dtos.ClientReadinessEntryLocalizedDTO, error)
	AddClientGoalPhase(ctx context.Context, cmd *commands.CreateClientGoalPhaseCommand) (*dtos.ClientGoalPhaseDTO, error)
	ListClientGoalPhases(ctx context.Context, clientID uuid.UUID, activeOn *time.Time) ([]dtos.ClientGoalPhaseDTO, error)
	AddSelfGoalPhase(ctx context.Context, cmd *commands.CreateSelfGoalPhaseCommand) (*dtos.ClientGoalPhaseDTO, error)
	ListSelfGoalPhases(ctx context.Context, activeOn *time.Time) ([]dtos.ClientGoalPhaseDTO, error)
}
