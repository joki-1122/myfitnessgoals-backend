package services

import (
	"context"
	"errors"

	"myfitnessgoals-api/internal/application/commands"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"go.uber.org/zap"
)

// TranslateError translates the error message based on the request language context.
func TranslateError(ctx context.Context, err error) error {
	lang := contextutils.GetLanguage(ctx)

	var appError *apperrors.AppError
	if errors.As(err, &appError) {
		// Localize the user-facing copy only; keep Message English so logs stay English.
		appError.DisplayMessage = localization.Translate(lang, appError.Message)
		return appError
	}

	// Return original error if it's not an AppError
	return err
}

// Translate translates a message based on the request language context.
func Translate(ctx context.Context, msg string) string {
	lang := contextutils.GetLanguage(ctx)
	return localization.Translate(lang, msg)
}

// validateExerciseSetModalities fetches each exercise's template and validates
// that all set commands contain the required fields for the template's modality.
func validateExerciseSetModalities(
	ctx context.Context,
	exerciseTemplateRepo repositories.ExerciseTemplateRepository,
	logger logging.UnifiedLogger,
	exerciseCommands []commands.CreateExerciseCommand,
) error {
	for _, ec := range exerciseCommands {
		template, err := exerciseTemplateRepo.GetTemplate(ctx, ec.ExerciseTemplateId)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to fetch exercise template for modality validation",
				zap.String("template_id", ec.ExerciseTemplateId.String()),
				zap.Error(err))
			return err
		}
		for i := range ec.Sets {
			setCmd := &ec.Sets[i]
			if err := template.Modality.ValidateSetFields(setCmd.LoadGrams, setCmd.Reps, setCmd.DistanceMillimeters, setCmd.DurationSeconds); err != nil {
				return TranslateError(ctx, err)
			}
		}
	}
	return nil
}
