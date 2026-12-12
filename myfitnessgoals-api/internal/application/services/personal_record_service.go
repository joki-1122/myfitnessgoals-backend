package services

import (
	"context"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"go.uber.org/zap"
)

var _ interfaces.PersonalRecordService = (*PersonalRecordService)(nil)

type PersonalRecordService struct {
	personalRecordRepo repositories.PersonalRecordRepository
	current            interfaces.CurrentUserService
	logger             logging.UnifiedLogger
}

func NewPersonalRecordService(
	personalRecordRepo repositories.PersonalRecordRepository,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *PersonalRecordService {
	return &PersonalRecordService{
		personalRecordRepo: personalRecordRepo,
		current:            current,
		logger:             logger,
	}
}

func (s *PersonalRecordService) GetAllCurrentBests(ctx context.Context) ([]dtos.PersonalRecordDto, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	records, err := s.personalRecordRepo.GetAllCurrentBests(ctx, user.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch current personal records", zap.String("user_id", user.Id.String()), zap.Error(err))
		return nil, err
	}

	return dtos.ToPersonalRecordDtos(records), nil
}
