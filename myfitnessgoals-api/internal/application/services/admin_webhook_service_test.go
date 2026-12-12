package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Stubs ---

type adminWebhookMockRepository struct {
	paginatedEvents []entities.WebhookEvent
	paginatedTotal  int64
	eventTypeCounts []repositories.WebhookEventTypeCount
	err             error
}

func (m *adminWebhookMockRepository) TryClaim(_ context.Context, _ *entities.WebhookEvent) error {
	return m.err
}

func (m *adminWebhookMockRepository) GetPaginated(_ context.Context, _, _ int, _, _ *time.Time, _ string) ([]entities.WebhookEvent, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.paginatedEvents, m.paginatedTotal, nil
}

func (m *adminWebhookMockRepository) GetEventTypeCounts(_ context.Context, _, _ *time.Time) ([]repositories.WebhookEventTypeCount, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.eventTypeCounts, nil
}

// --- Test Logger ---

type adminWebhookTestLogger struct{}

func (l *adminWebhookTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *adminWebhookTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *adminWebhookTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminWebhookTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminWebhookTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *adminWebhookTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *adminWebhookTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *adminWebhookTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *adminWebhookTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Test Helpers ---

func newAdminWebhookTestEvent(id, eventType string) entities.WebhookEvent {
	return entities.WebhookEvent{
		ID:          id,
		Type:        eventType,
		ProcessedAt: time.Now().UTC(),
	}
}

func adminWebhookTimePtr(t time.Time) *time.Time {
	return &t
}

// --- Tests ---

func TestAdminWebhookService_GetWebhookEventsPaginated(t *testing.T) {
	tests := []struct {
		name      string
		page      int
		pageSize  int
		from      *time.Time
		to        *time.Time
		category  string
		mockSetup func(*adminWebhookMockRepository)
		wantErr   bool
		validate  func(*testing.T, dtos.PaginatedResponse[dtos.WebhookEventDto])
	}{
		{
			name:     "success - returns paginated webhook events",
			page:     1,
			pageSize: 10,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{
					newAdminWebhookTestEvent("evt_001", "checkout.session.completed"),
					newAdminWebhookTestEvent("evt_002", "customer.subscription.created"),
					newAdminWebhookTestEvent("evt_003", "invoice.paid"),
				}
				m.paginatedTotal = 3
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				assert.Equal(t, 1, result.Page)
				assert.Equal(t, 10, result.PageSize)
				assert.Equal(t, int64(3), result.TotalItems)
				assert.Equal(t, 1, result.TotalPages)
				require.Len(t, result.Items, 3)
				assert.Equal(t, "evt_001", result.Items[0].ID)
				assert.Equal(t, "checkout.session.completed", result.Items[0].Type)
				assert.Equal(t, "checkout", result.Items[0].Category)
			},
		},
		{
			name:     "success - with date range and category filters",
			page:     1,
			pageSize: 10,
			from:     adminWebhookTimePtr(time.Now().UTC().Add(-7 * 24 * time.Hour)),
			to:       adminWebhookTimePtr(time.Now().UTC()),
			category: "subscription",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{
					newAdminWebhookTestEvent("evt_sub_001", "customer.subscription.created"),
					newAdminWebhookTestEvent("evt_sub_002", "customer.subscription.updated"),
				}
				m.paginatedTotal = 2
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				require.Len(t, result.Items, 2)
				assert.Equal(t, int64(2), result.TotalItems)
				// All returned events should be subscription category
				for _, item := range result.Items {
					assert.Equal(t, "subscription", item.Category)
				}
			},
		},
		{
			name:     "empty results - no events found",
			page:     1,
			pageSize: 10,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{}
				m.paginatedTotal = 0
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				assert.Empty(t, result.Items)
				assert.Equal(t, int64(0), result.TotalItems)
				assert.Equal(t, 0, result.TotalPages)
			},
		},
		{
			name:     "empty results - page beyond available data",
			page:     5,
			pageSize: 10,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{}
				m.paginatedTotal = 3 // Only 3 items total, page 5 is empty
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				assert.Empty(t, result.Items)
				assert.Equal(t, int64(3), result.TotalItems)
				assert.Equal(t, 5, result.Page)
			},
		},
		{
			name:     "error - repository failure",
			page:     1,
			pageSize: 10,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.err = errors.New("database connection failed")
			},
			wantErr: true,
		},
		{
			name:     "success - second page with pagination",
			page:     2,
			pageSize: 2,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{
					newAdminWebhookTestEvent("evt_003", "invoice.paid"),
				}
				m.paginatedTotal = 5 // 5 items, 2 per page = 3 pages
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				assert.Equal(t, 2, result.Page)
				assert.Equal(t, 2, result.PageSize)
				assert.Equal(t, int64(5), result.TotalItems)
				assert.Equal(t, 3, result.TotalPages)
				require.Len(t, result.Items, 1)
			},
		},
		{
			name:     "success - category filter for invoice events",
			page:     1,
			pageSize: 10,
			category: "invoice",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{
					newAdminWebhookTestEvent("evt_inv_001", "invoice.paid"),
					newAdminWebhookTestEvent("evt_inv_002", "invoice.payment_failed"),
				}
				m.paginatedTotal = 2
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				require.Len(t, result.Items, 2)
				for _, item := range result.Items {
					assert.Equal(t, "invoice", item.Category)
				}
			},
		},
		{
			name:     "success - preserves category via entity method",
			page:     1,
			pageSize: 10,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{
					newAdminWebhookTestEvent("evt_other", "unknown.event.type"),
				}
				m.paginatedTotal = 1
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				require.Len(t, result.Items, 1)
				// Unknown event types map to "other" category
				assert.Equal(t, "other", result.Items[0].Category)
			},
		},
		{
			name:     "edge case - zero page size",
			page:     1,
			pageSize: 0,
			mockSetup: func(m *adminWebhookMockRepository) {
				m.paginatedEvents = []entities.WebhookEvent{
					newAdminWebhookTestEvent("evt_001", "checkout.session.completed"),
				}
				m.paginatedTotal = 1
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.WebhookEventDto]) {
				assert.Equal(t, 0, result.TotalPages) // pageSize 0 means 0 pages
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			mockRepo := &adminWebhookMockRepository{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockRepo)
			}

			service := NewAdminWebhook(mockRepo, &adminWebhookTestLogger{})

			result, err := service.GetWebhookEventsPaginated(ctx, tt.page, tt.pageSize, tt.from, tt.to, tt.category)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, dtos.PaginatedResponse[dtos.WebhookEventDto]{}, result)
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}
		})
	}
}

func TestAdminWebhookService_GetWebhookStats(t *testing.T) {
	tests := []struct {
		name      string
		from      *time.Time
		to        *time.Time
		mockSetup func(*adminWebhookMockRepository)
		wantErr   bool
		validate  func(*testing.T, dtos.WebhookStatsDto)
	}{
		{
			name: "success - returns stats with multiple event types",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{
					{Type: "checkout.session.completed", Count: 10},
					{Type: "customer.subscription.created", Count: 5},
					{Type: "invoice.paid", Count: 8},
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				assert.Equal(t, int64(23), result.TotalProcessed)
				require.Len(t, result.ByType, 3)
				assert.Equal(t, "checkout.session.completed", result.ByType[0].Type)
				assert.Equal(t, int64(10), result.ByType[0].Count)
				assert.Equal(t, "checkout", result.ByType[0].Category)
				assert.Equal(t, "customer.subscription.created", result.ByType[1].Type)
				assert.Equal(t, int64(5), result.ByType[1].Count)
				assert.Equal(t, "subscription", result.ByType[1].Category)
				assert.Equal(t, "invoice.paid", result.ByType[2].Type)
				assert.Equal(t, int64(8), result.ByType[2].Count)
				assert.Equal(t, "invoice", result.ByType[2].Category)
			},
		},
		{
			name: "empty counts - no events in time range",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				assert.Equal(t, int64(0), result.TotalProcessed)
				assert.Empty(t, result.ByType)
			},
		},
		{
			name: "success - with date range filter",
			from: adminWebhookTimePtr(time.Now().UTC().Add(-30 * 24 * time.Hour)),
			to:   adminWebhookTimePtr(time.Now().UTC()),
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{
					{Type: "invoice.paid", Count: 15},
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				assert.Equal(t, int64(15), result.TotalProcessed)
				require.Len(t, result.ByType, 1)
				assert.Equal(t, "invoice.paid", result.ByType[0].Type)
				assert.Equal(t, "invoice", result.ByType[0].Category)
			},
		},
		{
			name: "success - single event type",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{
					{Type: "customer.subscription.deleted", Count: 3},
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				assert.Equal(t, int64(3), result.TotalProcessed)
				require.Len(t, result.ByType, 1)
				assert.Equal(t, "subscription", result.ByType[0].Category)
			},
		},
		{
			name: "success - preserves order from repository",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{
					{Type: "invoice.payment_failed", Count: 2},
					{Type: "checkout.session.completed", Count: 50},
					{Type: "customer.subscription.updated", Count: 7},
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				require.Len(t, result.ByType, 3)
				// Order should be preserved as returned by the repository
				assert.Equal(t, "invoice.payment_failed", result.ByType[0].Type)
				assert.Equal(t, "checkout.session.completed", result.ByType[1].Type)
				assert.Equal(t, "customer.subscription.updated", result.ByType[2].Type)
			},
		},
		{
			name: "success - zero counts for event types",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{
					{Type: "checkout.session.completed", Count: 0},
					{Type: "invoice.paid", Count: 0},
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				assert.Equal(t, int64(0), result.TotalProcessed)
				require.Len(t, result.ByType, 2)
				// Event types are present even with zero counts
				assert.Equal(t, int64(0), result.ByType[0].Count)
				assert.Equal(t, int64(0), result.ByType[1].Count)
			},
		},
		{
			name: "error - repository failure",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.err = errors.New("database connection failed")
			},
			wantErr: true,
		},
		{
			name: "success - large count values",
			mockSetup: func(m *adminWebhookMockRepository) {
				m.eventTypeCounts = []repositories.WebhookEventTypeCount{
					{Type: "checkout.session.completed", Count: 999999999},
					{Type: "invoice.paid", Count: 999999999},
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.WebhookStatsDto) {
				assert.Equal(t, int64(1999999998), result.TotalProcessed)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			mockRepo := &adminWebhookMockRepository{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockRepo)
			}

			service := NewAdminWebhook(mockRepo, &adminWebhookTestLogger{})

			result, err := service.GetWebhookStats(ctx, tt.from, tt.to)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, dtos.WebhookStatsDto{}, result)
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}
		})
	}
}
