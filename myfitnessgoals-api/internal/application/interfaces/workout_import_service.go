package interfaces

import (
	"context"
	"io"

	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type WorkoutImportService interface {
	ImportFromCSV(ctx context.Context, r io.Reader, exerciseMappings map[string]uuid.UUID, timezone string, dryRun bool) (*dtos.WorkoutImportResultDto, error)
}
