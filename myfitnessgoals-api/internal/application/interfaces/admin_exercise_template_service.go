package interfaces

import (
	"context"
	"mime/multipart"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type AdminExerciseTemplateService interface {
	CreateSystemTemplate(ctx context.Context, cmd *commands.CreateExerciseTemplateCommand) (uuid.UUID, error)
	UpdateSystemTemplate(ctx context.Context, cmd *commands.UpdateExerciseTemplateCommand) error
	DeleteSystemTemplate(ctx context.Context, id uuid.UUID) error
	GetPaginatedSystemTemplates(ctx context.Context, page, pageSize int, search, muscleGroup, equipment string) (dtos.PaginatedResponse[dtos.AdminExerciseTemplateDto], error)
	UploadTemplateImage(ctx context.Context, id uuid.UUID, file *multipart.FileHeader) (string, error)
}
