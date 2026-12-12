package services

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.AdminClientService = (*AdminClientService)(nil)

// AdminClientService is the application-layer service that powers the admin
// clients page. It composes the client repository (browse + stats) into the
// DTOs the API exposes.
type AdminClientService struct {
	clientRepo repositories.ClientRepository
	logger     logging.UnifiedLogger
}

func NewAdminClient(
	clientRepo repositories.ClientRepository,
	logger logging.UnifiedLogger,
) *AdminClientService {
	return &AdminClientService{
		clientRepo: clientRepo,
		logger:     logger,
	}
}

// GetPaginatedClients returns one page of clients enriched with their assigned
// trainer. trainerId and unassignedOnly are mutually exclusive at the repo
// layer; passing both is harmless (trainerId wins).
func (s *AdminClientService) GetPaginatedClients(
	ctx context.Context,
	page, pageSize int,
	search string,
	trainerId *uuid.UUID,
	unassignedOnly bool,
	sort string,
) (dtos.PaginatedResponse[dtos.AdminClientDto], error) {

	s.logger.InfoContext(ctx, "Admin fetching paginated clients",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.String("search", search),
		zap.Bool("has_trainer_filter", trainerId != nil),
		zap.Bool("unassigned_only", unassignedOnly),
		zap.String("sort", sort))

	rows, total, err := s.clientRepo.GetPaginatedAdmin(ctx, page, pageSize, search, trainerId, unassignedOnly, sort)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch paginated admin clients", zap.Error(err))
		return dtos.PaginatedResponse[dtos.AdminClientDto]{}, err
	}

	items := dtos.ToAdminClientDtos(rows)
	response := dtos.NewPaginatedResponse(items, page, pageSize, total)

	s.logger.InfoContext(ctx, "Admin fetched paginated clients",
		zap.Int64("total_items", total),
		zap.Int("returned_count", len(items)))

	return response, nil
}

// GetClientStats returns the acquisition rollup for the admin overview card.
func (s *AdminClientService) GetClientStats(
	ctx context.Context,
	days int,
) (dtos.AdminClientStatsDto, error) {

	s.logger.InfoContext(ctx, "Admin fetching client stats", zap.Int("days", days))

	stats, err := s.clientRepo.GetClientStats(ctx, days)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch admin client stats", zap.Error(err))
		return dtos.AdminClientStatsDto{}, err
	}

	return dtos.ToAdminClientStatsDto(stats), nil
}
