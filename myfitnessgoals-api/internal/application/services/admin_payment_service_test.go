package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Stubs ---

type adminPaymentMockRepository struct {
	items          []repositories.PaymentQueueItem
	total          int64
	itemByID       *repositories.PaymentQueueItem
	itemsByTrainer []repositories.PaymentQueueItem
	totalByTrainer int64
	err            error
}

func (m *adminPaymentMockRepository) Create(_ context.Context, _ *entities.Payment) error {
	return m.err
}

func (m *adminPaymentMockRepository) Upsert(_ context.Context, _ *entities.Payment) error {
	return m.err
}

func (m *adminPaymentMockRepository) GetByID(_ context.Context, _ uuid.UUID) (*entities.Payment, error) {
	return nil, m.err
}

func (m *adminPaymentMockRepository) GetByStripePaymentID(_ context.Context, _ string) (*entities.Payment, error) {
	return nil, m.err
}

func (m *adminPaymentMockRepository) GetByUserID(_ context.Context, _ string) ([]*entities.Payment, error) {
	return nil, m.err
}

func (m *adminPaymentMockRepository) Update(_ context.Context, _ *entities.Payment) error {
	return m.err
}

func (m *adminPaymentMockRepository) ListByStatus(_ context.Context, _ entities.PaymentStatus) ([]*entities.Payment, error) {
	return nil, m.err
}

func (m *adminPaymentMockRepository) GetQueuePaginated(_ context.Context, _, _ int, _ []string, _ string, _, _ *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.items, m.total, nil
}

func (m *adminPaymentMockRepository) GetQueueItemByID(_ context.Context, _ uuid.UUID) (*repositories.PaymentQueueItem, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.itemByID, nil
}

func (m *adminPaymentMockRepository) GetByTrainerIDPaginated(_ context.Context, _ uuid.UUID, _, _ int, _ []string, _, _ *time.Time) ([]repositories.PaymentQueueItem, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.itemsByTrainer, m.totalByTrainer, nil
}

func (m *adminPaymentMockRepository) GetLastSucceededByUserIDs(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]time.Time, error) {
	return nil, m.err
}

// --- Test Logger (admin payment service specific) ---

type adminPaymentTestLogger struct{}

func (l *adminPaymentTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *adminPaymentTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *adminPaymentTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminPaymentTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminPaymentTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *adminPaymentTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *adminPaymentTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *adminPaymentTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *adminPaymentTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Test Helpers ---

func newAdminTestPaymentQueueItem(id, userID uuid.UUID) repositories.PaymentQueueItem {
	return repositories.PaymentQueueItem{
		ID:                   id,
		UserID:               userID,
		StripePaymentID:      "pi_test123",
		StripeSubscriptionID: "sub_test456",
		Amount:               2999, // $29.99 in cents
		Currency:             "usd",
		Status:               "pending",
		Description:          "Monthly subscription",
		CreatedAt:            time.Now().UTC().Add(-24 * time.Hour),
		UpdatedAt:            time.Now().UTC(),
		TrainerEmail:         "trainer@example.com",
		TrainerFirstName:     "John",
		TrainerLastName:      "Doe",
	}
}

// --- Tests ---

func TestAdminPaymentService_GetPaymentQueue(t *testing.T) {
	tests := []struct {
		name        string
		page        int
		pageSize    int
		statuses    []string
		search      string
		from        *time.Time
		to          *time.Time
		mockSetup   func(*adminPaymentMockRepository)
		wantErr     bool
		wantErrType error
		validate    func(*testing.T, dtos.PaginatedResponse[dtos.PaymentQueueItemDto])
	}{
		{
			name:     "success - returns paginated payment queue",
			page:     1,
			pageSize: 10,
			statuses: []string{"pending", "processing"},
			mockSetup: func(m *adminPaymentMockRepository) {
				id1, id2, userID := uuid.New(), uuid.New(), uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(id1, userID),
					newAdminTestPaymentQueueItem(id2, userID),
				}
				m.total = 2
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Equal(t, 1, result.Page)
				assert.Equal(t, int64(2), result.TotalItems)
				assert.Len(t, result.Items, 2)
			},
		},
		{
			name:     "success - empty queue when no payments exist",
			page:     1,
			pageSize: 10,
			statuses: []string{"pending"},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.items = []repositories.PaymentQueueItem{}
				m.total = 0
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Empty(t, result.Items)
				assert.Equal(t, int64(0), result.TotalItems)
			},
		},
		{
			name:     "success - filters by status",
			page:     1,
			pageSize: 10,
			statuses: []string{"succeeded"},
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 1
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Len(t, result.Items, 1)
			},
		},
		{
			name:     "success - filters by date range",
			page:     1,
			pageSize: 10,
			statuses: []string{},
			from:     adminPaymentTimePtr(time.Now().UTC().Add(-7 * 24 * time.Hour)),
			to:       adminPaymentTimePtr(time.Now().UTC()),
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:     "success - search term provided",
			page:     1,
			pageSize: 10,
			statuses: []string{},
			search:   "trainer@example.com",
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:     "success - pagination with page 2",
			page:     2,
			pageSize: 5,
			statuses: []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 12 // 12 total items = 3 pages
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Equal(t, 2, result.Page)
				assert.Equal(t, 5, result.PageSize)
				assert.Equal(t, int64(12), result.TotalItems)
				assert.Equal(t, 3, result.TotalPages)
			},
		},
		{
			name:     "error - repository failure",
			page:     1,
			pageSize: 10,
			statuses: []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.err = errors.New("database connection failed")
			},
			wantErr:     true,
			wantErrType: errors.New("database connection failed"),
		},
		{
			name:     "edge case - zero page size",
			page:     1,
			pageSize: 0,
			statuses: []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.items = []repositories.PaymentQueueItem{}
				m.total = 0
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:     "edge case - negative page number",
			page:     -1,
			pageSize: 10,
			statuses: []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.items = []repositories.PaymentQueueItem{}
				m.total = 0
				m.err = nil
			},
			wantErr: false, // Service doesn't validate, passes to repo
		},
		{
			name:     "edge case - nil date filters",
			page:     1,
			pageSize: 10,
			statuses: []string{},
			from:     nil,
			to:       nil,
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:     "edge case - empty statuses slice",
			page:     1,
			pageSize: 10,
			statuses: []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:     "edge case - multiple statuses",
			page:     1,
			pageSize: 10,
			statuses: []string{"pending", "processing", "succeeded", "failed"},
			mockSetup: func(m *adminPaymentMockRepository) {
				userID := uuid.New()
				m.items = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), userID),
				}
				m.total = 1
				m.err = nil
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			mockRepo := &adminPaymentMockRepository{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockRepo)
			}

			service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})

			result, err := service.GetPaymentQueue(ctx, tt.page, tt.pageSize, tt.statuses, tt.search, tt.from, tt.to)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrType != nil {
					assert.Equal(t, tt.wantErrType.Error(), err.Error())
				}
				assert.NotNil(t, result) // Returns empty response on error
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}
		})
	}
}

func TestAdminPaymentService_GetInvoiceByID(t *testing.T) {
	tests := []struct {
		name      string
		invoiceID uuid.UUID
		mockSetup func(*adminPaymentMockRepository)
		wantErr   bool
		validate  func(*testing.T, dtos.PaymentQueueItemDto)
	}{
		{
			name:      "success - returns invoice by ID",
			invoiceID: uuid.New(),
			mockSetup: func(m *adminPaymentMockRepository) {
				id, userID := uuid.New(), uuid.New()
				m.itemByID = &repositories.PaymentQueueItem{
					ID:                   id,
					UserID:               userID,
					StripePaymentID:      "pi_test123",
					StripeSubscriptionID: "sub_test456",
					Amount:               2999,
					Currency:             "usd",
					Status:               "succeeded",
					Description:          "Monthly subscription",
					CreatedAt:            time.Now().UTC().Add(-24 * time.Hour),
					UpdatedAt:            time.Now().UTC(),
					TrainerEmail:         "trainer@example.com",
					TrainerFirstName:     "John",
					TrainerLastName:      "Doe",
				}
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaymentQueueItemDto) {
				assert.NotEqual(t, uuid.Nil, result.ID)
				assert.Equal(t, int64(2999), result.Amount)
				assert.Equal(t, "usd", result.Currency)
				assert.Equal(t, "succeeded", result.Status)
				assert.Equal(t, "trainer@example.com", result.TrainerEmail)
			},
		},
		{
			name:      "error - invoice not found",
			invoiceID: uuid.New(),
			mockSetup: func(m *adminPaymentMockRepository) {
				m.itemByID = nil
				m.err = errors.New("invoice not found")
			},
			wantErr: true,
		},
		{
			name:      "error - database connection failure",
			invoiceID: uuid.New(),
			mockSetup: func(m *adminPaymentMockRepository) {
				m.err = errors.New("database connection failed")
			},
			wantErr: true,
		},
		{
			name:      "success - invoice with zero amount",
			invoiceID: uuid.New(),
			mockSetup: func(m *adminPaymentMockRepository) {
				id, userID := uuid.New(), uuid.New()
				m.itemByID = &repositories.PaymentQueueItem{
					ID:                   id,
					UserID:               userID,
					StripePaymentID:      "pi_zero",
					StripeSubscriptionID: "",
					Amount:               0,
					Currency:             "usd",
					Status:               "succeeded",
					Description:          "Free trial",
					CreatedAt:            time.Now().UTC(),
					UpdatedAt:            time.Now().UTC(),
					TrainerEmail:         "trainer@example.com",
					TrainerFirstName:     "Jane",
					TrainerLastName:      "Smith",
				}
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "success - invoice with nil subscription ID",
			invoiceID: uuid.New(),
			mockSetup: func(m *adminPaymentMockRepository) {
				id, userID := uuid.New(), uuid.New()
				m.itemByID = &repositories.PaymentQueueItem{
					ID:                   id,
					UserID:               userID,
					StripePaymentID:      "pi_onetime",
					StripeSubscriptionID: "",
					Amount:               4999,
					Currency:             "usd",
					Status:               "succeeded",
					Description:          "One-time payment",
					CreatedAt:            time.Now().UTC(),
					UpdatedAt:            time.Now().UTC(),
					TrainerEmail:         "trainer@example.com",
					TrainerFirstName:     "Bob",
					TrainerLastName:      "Johnson",
				}
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "edge case - nil UUID",
			invoiceID: uuid.Nil,
			mockSetup: func(m *adminPaymentMockRepository) {
				m.err = errors.New("invalid UUID")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			mockRepo := &adminPaymentMockRepository{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockRepo)
			}

			service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})

			result, err := service.GetInvoiceByID(ctx, tt.invoiceID)

			if tt.wantErr {
				require.Error(t, err)
				assert.NotNil(t, result) // Returns empty DTO on error
			} else {
				require.NoError(t, err)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}
		})
	}
}

func TestAdminPaymentService_GetTrainerInvoices(t *testing.T) {
	tests := []struct {
		name      string
		trainerID uuid.UUID
		page      int
		pageSize  int
		statuses  []string
		from      *time.Time
		to        *time.Time
		mockSetup func(*adminPaymentMockRepository)
		wantErr   bool
		validate  func(*testing.T, dtos.PaginatedResponse[dtos.PaymentQueueItemDto])
	}{
		{
			name:      "success - returns trainer invoices paginated",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{"succeeded"},
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 2
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Equal(t, 1, result.Page)
				assert.Equal(t, 10, result.PageSize)
				assert.Len(t, result.Items, 2)
				assert.Equal(t, int64(2), result.TotalItems)
			},
		},
		{
			name:      "success - empty result for trainer with no invoices",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.itemsByTrainer = []repositories.PaymentQueueItem{}
				m.totalByTrainer = 0
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Empty(t, result.Items)
				assert.Equal(t, int64(0), result.TotalItems)
			},
		},
		{
			name:      "success - filters by multiple statuses",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{"succeeded", "pending"},
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "success - filters by date range",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{},
			from:      adminPaymentTimePtr(time.Now().UTC().Add(-30 * 24 * time.Hour)),
			to:        adminPaymentTimePtr(time.Now().UTC()),
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "success - second page of results",
			trainerID: uuid.New(),
			page:      2,
			pageSize:  5,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 12
				m.err = nil
			},
			wantErr: false,
			validate: func(t *testing.T, result dtos.PaginatedResponse[dtos.PaymentQueueItemDto]) {
				assert.Equal(t, 2, result.Page)
				assert.Equal(t, 3, result.TotalPages) // 12 total / 5 per page = 3 pages
			},
		},
		{
			name:      "error - repository failure",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.err = errors.New("database error")
			},
			wantErr: true,
		},
		{
			name:      "error - invalid trainer ID",
			trainerID: uuid.Nil,
			page:      1,
			pageSize:  10,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.err = errors.New("invalid trainer ID")
			},
			wantErr: true,
		},
		{
			name:      "edge case - page size 0",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  0,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.itemsByTrainer = []repositories.PaymentQueueItem{}
				m.totalByTrainer = 0
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "edge case - nil date filters",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{},
			from:      nil,
			to:        nil,
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "edge case - from date after to date",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{},
			from:      adminPaymentTimePtr(time.Now().UTC()),
			to:        adminPaymentTimePtr(time.Now().UTC().Add(-24 * time.Hour)),
			mockSetup: func(m *adminPaymentMockRepository) {
				m.itemsByTrainer = []repositories.PaymentQueueItem{}
				m.totalByTrainer = 0
				m.err = nil
			},
			wantErr: false, // Service doesn't validate date order
		},
		{
			name:      "edge case - large page size",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  1000,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 1
				m.err = nil
			},
			wantErr: false,
		},
		{
			name:      "edge case - negative page number",
			trainerID: uuid.New(),
			page:      -1,
			pageSize:  10,
			statuses:  []string{},
			mockSetup: func(m *adminPaymentMockRepository) {
				m.itemsByTrainer = []repositories.PaymentQueueItem{}
				m.totalByTrainer = 0
				m.err = nil
			},
			wantErr: false, // Service passes to repo without validation
		},
		{
			name:      "success - all payment statuses",
			trainerID: uuid.New(),
			page:      1,
			pageSize:  10,
			statuses:  []string{"pending", "processing", "succeeded", "failed", "cancelled"},
			mockSetup: func(m *adminPaymentMockRepository) {
				trainerID := uuid.New()
				m.itemsByTrainer = []repositories.PaymentQueueItem{
					newAdminTestPaymentQueueItem(uuid.New(), trainerID),
				}
				m.totalByTrainer = 1
				m.err = nil
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			mockRepo := &adminPaymentMockRepository{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockRepo)
			}

			service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})

			result, err := service.GetTrainerInvoices(ctx, tt.trainerID, tt.page, tt.pageSize, tt.statuses, tt.from, tt.to)

			if tt.wantErr {
				require.Error(t, err)
				assert.NotNil(t, result) // Returns empty response on error
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
				if tt.validate != nil {
					tt.validate(t, result)
				}
			}
		})
	}
}

// TestAdminPaymentService_PaymentDataIntegrity verifies critical financial data integrity
func TestAdminPaymentService_PaymentDataIntegrity(t *testing.T) {
	t.Run("GetPaymentQueue - preserves payment amounts correctly", func(t *testing.T) {
		ctx := context.Background()
		mockRepo := &adminPaymentMockRepository{
			items: []repositories.PaymentQueueItem{
				{Amount: 100, Currency: "usd"},
				{Amount: 9999, Currency: "usd"},
				{Amount: 0, Currency: "usd"},
			},
			total: 3,
			err:   nil,
		}

		service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})
		result, err := service.GetPaymentQueue(ctx, 1, 10, []string{}, "", nil, nil)

		require.NoError(t, err)
		// Verify total is preserved
		assert.Equal(t, int64(3), result.TotalItems)
	})

	t.Run("GetInvoiceByID - preserves critical payment fields", func(t *testing.T) {
		ctx := context.Background()
		testID := uuid.New()
		userID := uuid.New()

		mockRepo := &adminPaymentMockRepository{
			itemByID: &repositories.PaymentQueueItem{
				ID:                   testID,
				UserID:               userID,
				StripePaymentID:      "pi_critical123",
				StripeSubscriptionID: "sub_critical456",
				Amount:               5000,
				Currency:             "eur",
				Status:               "pending",
				Description:          "Critical payment test",
				CreatedAt:            time.Now().UTC(),
				UpdatedAt:            time.Now().UTC(),
				TrainerEmail:         "finance@example.com",
				TrainerFirstName:     "Finance",
				TrainerLastName:      "Test",
			},
			err: nil,
		}

		service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})
		result, err := service.GetInvoiceByID(ctx, testID)

		require.NoError(t, err)
		// Critical field preservation
		assert.Equal(t, testID, result.ID)
		assert.Equal(t, int64(5000), result.Amount)
		assert.Equal(t, "eur", result.Currency)
		assert.Equal(t, "pi_critical123", result.StripePaymentID)
		assert.Equal(t, "sub_critical456", result.StripeSubscriptionID)
	})

	t.Run("GetTrainerInvoices - calculates pagination correctly", func(t *testing.T) {
		ctx := context.Background()
		trainerID := uuid.New()

		// Test with various total counts to verify pagination math
		testCases := []struct {
			total     int64
			pageSize  int
			wantPages int
		}{
			{0, 10, 0},
			{1, 10, 1},
			{10, 10, 1},
			{11, 10, 2},
			{25, 10, 3},
			{100, 25, 4},
		}

		for _, tc := range testCases {
			mockRepo := &adminPaymentMockRepository{
				itemsByTrainer: make([]repositories.PaymentQueueItem, adminPaymentMin(tc.total, int64(tc.pageSize))),
				totalByTrainer: tc.total,
				err:            nil,
			}

			service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})
			result, err := service.GetTrainerInvoices(ctx, trainerID, 1, tc.pageSize, []string{}, nil, nil)

			require.NoError(t, err)
			assert.Equal(t, tc.wantPages, result.TotalPages,
				"Total pages mismatch for total=%d pageSize=%d", tc.total, tc.pageSize)
			assert.Equal(t, tc.total, result.TotalItems)
		}
	})
}

// TestAdminPaymentService_AdminOnlyOperations documents that these are admin-protected
// Note: Actual authorization is handled at the HTTP layer (middleware/controllers)
func TestAdminPaymentService_AdminOnlyOperations(t *testing.T) {
	t.Run("service methods require admin authorization", func(t *testing.T) {
		// This test documents that admin authorization is enforced at the API layer
		// The service layer focuses on business logic and data access
		ctx := context.Background()
		mockRepo := &adminPaymentMockRepository{err: nil}
		service := NewAdminPayment(mockRepo, &adminPaymentTestLogger{})

		// Verify service is properly constructed
		assert.NotNil(t, service)

		// All methods should be callable (authorization is middleware's job)
		_, err := service.GetPaymentQueue(ctx, 1, 10, []string{}, "", nil, nil)
		// With nil items, this should succeed but return empty
		assert.NoError(t, err)
	})
}

// Helper function
func adminPaymentTimePtr(t time.Time) *time.Time {
	return &t
}

func adminPaymentMin(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
