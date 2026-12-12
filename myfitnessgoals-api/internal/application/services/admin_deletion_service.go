package services

import (
	"context"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.AdminDeletionService = (*AdminDeletionService)(nil)

type AdminDeletionService struct {
	deletionRepo repositories.AccountDeletionRepository
	logger       logging.UnifiedLogger
}

func NewAdminDeletion(
	deletionRepo repositories.AccountDeletionRepository,
	logger logging.UnifiedLogger,
) interfaces.AdminDeletionService {
	return &AdminDeletionService{
		deletionRepo: deletionRepo,
		logger:       logger,
	}
}

// GetDeletionRecordsPaginated accepts a plaintext email in search and hashes it
// server-side before querying, so no plaintext PII is needed at the query layer.
func (s *AdminDeletionService) GetDeletionRecordsPaginated(ctx context.Context, page, pageSize int, status, accountType, search string, from, to *time.Time) (dtos.PaginatedResponse[dtos.AccountDeletionRecordDto], error) {
	emailHash := ""
	if strings.TrimSpace(search) != "" {
		emailHash = entities.HashEmail(search)
	}

	records, total, err := s.deletionRepo.GetPaginated(ctx, page, pageSize, status, accountType, emailHash, from, to)
	if err != nil {
		return dtos.PaginatedResponse[dtos.AccountDeletionRecordDto]{}, err
	}

	items := make([]dtos.AccountDeletionRecordDto, len(records))
	for i := range records {
		items[i] = dtos.ToAccountDeletionRecordDto(&records[i])
	}

	return dtos.NewPaginatedResponse(items, page, pageSize, total), nil
}
