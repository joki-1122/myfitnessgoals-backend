package services

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// testLogger implements logging.UnifiedLogger for testing
type syncTestLogger struct{}

func (l *syncTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *syncTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *syncTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *syncTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *syncTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *syncTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *syncTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *syncTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *syncTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// Sync-specific mock repositories for testing

type syncMockTrainerRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Trainer, error)
	getByIdsFunc   func(ctx context.Context, ids []uuid.UUID) ([]entities.Trainer, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
	}
}

func (m *syncMockTrainerRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Trainer, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted)
	}
	return []entities.Trainer{}, nil
}

func (m *syncMockTrainerRepo) Create(ctx context.Context, trainer *entities.Trainer) error {
	return nil
}

func (m *syncMockTrainerRepo) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	return true, nil
}

func (m *syncMockTrainerRepo) GetByTrainerId(ctx context.Context, id uuid.UUID) (*entities.Trainer, error) {
	return nil, nil
}

func (m *syncMockTrainerRepo) GetPaginated(ctx context.Context, page, pageSize int, search, verificationStatus, subscriptionFilter string, includeInternal bool, sort string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}

func (m *syncMockTrainerRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *syncMockTrainerRepo) Update(ctx context.Context, trainer *entities.Trainer) error {
	return nil
}

func (m *syncMockTrainerRepo) CountTotal(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *syncMockTrainerRepo) CountCreatedSince(ctx context.Context, since time.Time) (int64, error) {
	return 0, nil
}
func (m *syncMockTrainerRepo) GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.Trainer, error) {
	if m.getByIdsFunc != nil {
		return m.getByIdsFunc(ctx, ids)
	}
	return nil, nil
}

func (m *syncMockTrainerRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (m *syncMockTrainerRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type syncMockAccountRepo struct {
	account       *entities.Account
	err           error
	getByIDCalled bool
}

func (m *syncMockAccountRepo) Create(_ context.Context, _ *entities.Account) error { return nil }

func (m *syncMockAccountRepo) GetAccountByEmail(_ context.Context, _ string) (*entities.Account, error) {
	return nil, nil
}

func (m *syncMockAccountRepo) Update(_ context.Context, _ *entities.Account) error { return nil }

func (m *syncMockAccountRepo) UpdateLastActiveAt(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *syncMockAccountRepo) GetAccountById(_ context.Context, id uuid.UUID) (*entities.Account, error) {
	m.getByIDCalled = true
	if m.err != nil {
		return nil, m.err
	}
	if m.account != nil {
		return m.account, nil
	}
	return &entities.Account{Id: id}, nil
}

func (m *syncMockAccountRepo) GetFcmTokensByIds(_ context.Context, _ []uuid.UUID) ([]repositories.FcmTokenInfo, error) {
	return nil, nil
}

func (m *syncMockAccountRepo) CreateAccountAsset(_ context.Context, _ *entities.AccountAsset) error {
	return nil
}

func (m *syncMockAccountRepo) GetAccountAssetById(_ context.Context, _ uuid.UUID) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *syncMockAccountRepo) DeleteAccountAssetById(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *syncMockAccountRepo) GetAccountAssetByType(_ context.Context, _ uuid.UUID, _ string) (*entities.AccountAsset, error) {
	return nil, nil
}

func (m *syncMockAccountRepo) GetAccountForUpdate(_ context.Context, _ uuid.UUID) (*entities.Account, error) {
	return nil, nil
}

func (m *syncMockAccountRepo) Transaction(_ context.Context, _ func(context.Context, repositories.AccountRepository) error) error {
	return nil
}

func (m *syncMockAccountRepo) TransactionWithClient(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.ClientRepository) error) error {
	return nil
}

func (m *syncMockAccountRepo) TransactionWithTrainer(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository) error) error {
	return nil
}

func (m *syncMockAccountRepo) TransactionWithTrainerAndReferral(_ context.Context, _ func(context.Context, repositories.AccountRepository, repositories.TrainerRepository, repositories.AffiliateRepository, repositories.ReferralRepository) error) error {
	return nil
}

func (m *syncMockAccountRepo) AnonymizeAccount(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (m *syncMockAccountRepo) CountTrainersWithFreeAccess(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *syncMockAccountRepo) CountTrainersPendingVerification(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *syncMockAccountRepo) CountTrainersVerifiedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

type syncMockClientRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.Client, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		trainerId uuid.UUID
	}
}

func (m *syncMockClientRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.Client, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.trainerId = trainerId
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, trainerId)
	}
	return []entities.Client{}, nil
}

func (m *syncMockClientRepo) Create(ctx context.Context, client *entities.Client) error {
	return nil
}

func (m *syncMockClientRepo) GetClientById(ctx context.Context, id uuid.UUID) (*entities.Client, error) {
	return nil, nil
}

func (m *syncMockClientRepo) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}

func (m *syncMockClientRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *syncMockClientRepo) Update(ctx context.Context, client *entities.Client) error {
	return nil
}

func (m *syncMockClientRepo) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	return true, nil
}

func (m *syncMockClientRepo) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (m *syncMockClientRepo) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

type syncMockTrainingContractRepo struct {
	syncTrainerFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.TrainingContract, error)
	syncClientFunc        func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, clientId uuid.UUID) ([]entities.TrainingContract, error)
	syncTrainerCalled     bool
	syncClientCalled      bool
	syncTrainerCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		trainerId uuid.UUID
	}
	syncClientCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		clientId  uuid.UUID
	}
}

func (m *syncMockTrainingContractRepo) Create(ctx context.Context, contract *entities.TrainingContract) error {
	return nil
}

func (m *syncMockTrainingContractRepo) SyncTrainerTrainingContracts(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.TrainingContract, error) {
	m.syncTrainerCalled = true
	m.syncTrainerCalledWith.updatedAt = updatedAt
	m.syncTrainerCalledWith.chunk = chunk
	m.syncTrainerCalledWith.isDeleted = isDeleted
	m.syncTrainerCalledWith.trainerId = trainerId
	if m.syncTrainerFunc != nil {
		return m.syncTrainerFunc(ctx, updatedAt, chunk, isDeleted, trainerId)
	}
	return []entities.TrainingContract{}, nil
}

func (m *syncMockTrainingContractRepo) SyncClientTrainingContracts(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, clientId uuid.UUID) ([]entities.TrainingContract, error) {
	m.syncClientCalled = true
	m.syncClientCalledWith.updatedAt = updatedAt
	m.syncClientCalledWith.chunk = chunk
	m.syncClientCalledWith.isDeleted = isDeleted
	m.syncClientCalledWith.clientId = clientId
	if m.syncClientFunc != nil {
		return m.syncClientFunc(ctx, updatedAt, chunk, isDeleted, clientId)
	}
	return []entities.TrainingContract{}, nil
}

func (m *syncMockTrainingContractRepo) GetById(ctx context.Context, id uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (m *syncMockTrainingContractRepo) Update(ctx context.Context, contract *entities.TrainingContract) error {
	return nil
}

func (m *syncMockTrainingContractRepo) GetPaginated(ctx context.Context, userId uuid.UUID, userType string, page, pageSize int, search, status string) ([]entities.TrainingContract, int64, error) {
	return nil, 0, nil
}

func (m *syncMockTrainingContractRepo) ExistsByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error) {
	return false, nil
}

func (m *syncMockTrainingContractRepo) HasActiveContract(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error) {
	return false, nil
}

func (m *syncMockTrainingContractRepo) GetExpiredActiveContracts(_ context.Context) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (m *syncMockTrainingContractRepo) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

type syncMockChatRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, participantId uuid.UUID) ([]entities.Chat, error)
	getAllFunc     func(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error)
	syncCalled     bool
	getAllCalled   bool
	syncCalledWith struct {
		updatedAt     time.Time
		chunk         int
		isDeleted     *bool
		participantId uuid.UUID
	}
	getAllCalledWith struct {
		participantId uuid.UUID
		isDeleted     *bool
	}
}

func (m *syncMockChatRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, participantId uuid.UUID) ([]entities.Chat, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.participantId = participantId
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, participantId)
	}
	return []entities.Chat{}, nil
}

func (m *syncMockChatRepo) GetChatById(ctx context.Context, id uuid.UUID) (*entities.Chat, error) {
	return nil, nil
}

func (m *syncMockChatRepo) GetByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (*entities.Chat, error) {
	return nil, nil
}

func (m *syncMockChatRepo) Create(ctx context.Context, chat *entities.Chat) error {
	return nil
}

func (m *syncMockChatRepo) GetAll(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
	m.getAllCalled = true
	m.getAllCalledWith.participantId = participantId
	m.getAllCalledWith.isDeleted = isDeleted
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx, participantId, isDeleted)
	}
	return []entities.Chat{}, nil
}

type syncMockMessageRepo struct {
	syncFunc               func(ctx context.Context, chatId uuid.UUID, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Message, error)
	getOlderMessagesFunc   func(ctx context.Context, chatId uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error)
	syncCalled             bool
	getOlderMessagesCalled bool
	mu                     sync.Mutex
	syncCalledWith         struct {
		chatId    uuid.UUID
		updatedAt time.Time
		chunk     int
		isDeleted *bool
	}
	getOlderMessagesCalledWith struct {
		chatId               uuid.UUID
		lastMessageCreatedAt time.Time
	}
}

func (m *syncMockMessageRepo) SaveMessage(ctx context.Context, message *entities.Message) error {
	return nil
}

func (m *syncMockMessageRepo) GetById(ctx context.Context, messageId uuid.UUID) (*entities.Message, error) {
	return nil, nil
}

func (m *syncMockMessageRepo) Sync(ctx context.Context, chatId uuid.UUID, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Message, error) {
	m.syncCalled = true
	m.syncCalledWith.chatId = chatId
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	if m.syncFunc != nil {
		return m.syncFunc(ctx, chatId, updatedAt, chunk, isDeleted)
	}
	return []entities.Message{}, nil
}

func (m *syncMockMessageRepo) GetOlderMessages(ctx context.Context, chatId uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getOlderMessagesCalled = true
	m.getOlderMessagesCalledWith.chatId = chatId
	m.getOlderMessagesCalledWith.lastMessageCreatedAt = lastMessageCreatedAt
	if m.getOlderMessagesFunc != nil {
		return m.getOlderMessagesFunc(ctx, chatId, lastMessageCreatedAt)
	}
	return []entities.Message{}, nil
}

func (m *syncMockMessageRepo) CreateMessageAsset(ctx context.Context, messageAsset *entities.MessageAsset) error {
	return nil
}

func (m *syncMockMessageRepo) GetMessageAssets(ctx context.Context, messageId uuid.UUID) ([]entities.MessageAsset, error) {
	return nil, nil
}

func (m *syncMockMessageRepo) Transaction(ctx context.Context, fn func(context.Context, repositories.MessageRepository) error) error {
	return fn(ctx, m)
}

func (m *syncMockMessageRepo) MarkMessageAsSeen(ctx context.Context, messageId uuid.UUID) error {
	return nil
}

func (m *syncMockMessageRepo) DeleteMessage(_ context.Context, _ uuid.UUID, _ time.Time) ([]string, error) {
	return nil, nil
}

func (m *syncMockMessageRepo) MarkChatMessagesAsSeen(ctx context.Context, chatId, receiverId uuid.UUID) error {
	return nil
}

type syncMockExerciseTemplateRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		userId    uuid.UUID
	}
}

func (m *syncMockExerciseTemplateRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.userId = userId
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, userId)
	}
	return []entities.ExerciseTemplate{}, nil
}

func (m *syncMockExerciseTemplateRepo) CreateTemplate(ctx context.Context, template *entities.ExerciseTemplate) error {
	return nil
}

func (m *syncMockExerciseTemplateRepo) GetTemplate(ctx context.Context, id uuid.UUID) (*entities.ExerciseTemplate, error) {
	return nil, nil
}

func (m *syncMockExerciseTemplateRepo) UpdateTemplate(ctx context.Context, template *entities.ExerciseTemplate) error {
	return nil
}

func (m *syncMockExerciseTemplateRepo) UpdateTemplateImage(ctx context.Context, id uuid.UUID, imageUrl string) error {
	return nil
}

func (m *syncMockExerciseTemplateRepo) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *syncMockExerciseTemplateRepo) GetPaginated(ctx context.Context, page, pageSize int, search, muscleGroup, equipment string, mine *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (m *syncMockExerciseTemplateRepo) GetPaginatedAdmin(_ context.Context, _, _ int, _, _, _ string) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (m *syncMockExerciseTemplateRepo) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (m *syncMockExerciseTemplateRepo) FindByIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
}

type syncMockRoutineRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		userId    uuid.UUID
		userType  string
	}
}

func (m *syncMockRoutineRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.userId = userId
	m.syncCalledWith.userType = userType
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, userId, userType)
	}
	return []entities.Routine{}, nil
}

func (m *syncMockRoutineRepo) CreateRoutine(ctx context.Context, routine *entities.Routine) error {
	return nil
}

func (m *syncMockRoutineRepo) GetRoutine(ctx context.Context, id uuid.UUID) (*entities.Routine, error) {
	return nil, nil
}

func (m *syncMockRoutineRepo) GetRoutines(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.Routine, error) {
	return map[uuid.UUID]*entities.Routine{}, nil
}

func (m *syncMockRoutineRepo) UpdateRoutine(ctx context.Context, routine *entities.Routine) error {
	return nil
}

func (m *syncMockRoutineRepo) DeleteRoutine(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *syncMockRoutineRepo) GetRoutineCreatorId(_ context.Context, _ uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}

func (m *syncMockRoutineRepo) GetPaginated(ctx context.Context, userId uuid.UUID, userType string, page, pageSize int, search string, assigned *string, filterUserId, filterCreatedBy *uuid.UUID) ([]entities.Routine, int64, error) {
	return nil, 0, nil
}

func (m *syncMockRoutineRepo) IsRoutineAssignedToClient(ctx context.Context, clientId, trainerId uuid.UUID, title string) (bool, error) {
	return false, nil
}

type syncMockWorkoutRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Workout, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		userId    uuid.UUID
		userType  string
	}
}

func (m *syncMockWorkoutRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Workout, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.userId = userId
	m.syncCalledWith.userType = userType
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, userId, userType)
	}
	return []entities.Workout{}, nil
}

func (m *syncMockWorkoutRepo) CreateWorkout(ctx context.Context, workout *entities.Workout) error {
	return nil
}

func (m *syncMockWorkoutRepo) CreateWorkoutAndCompleteSession(ctx context.Context, workout *entities.Workout, session *entities.ScheduledSession) error {
	return nil
}

func (m *syncMockWorkoutRepo) GetWorkout(ctx context.Context, id uuid.UUID) (*entities.Workout, error) {
	return nil, nil
}

func (m *syncMockWorkoutRepo) UpdateWorkout(ctx context.Context, workout *entities.Workout) error {
	return nil
}

func (m *syncMockWorkoutRepo) DeleteWorkout(ctx context.Context, id uuid.UUID) (int, error) {
	return 0, nil
}

func (m *syncMockWorkoutRepo) GetPaginated(ctx context.Context, userId uuid.UUID, page, pageSize int, search string, dateFrom, dateTo *time.Time) ([]entities.Workout, int64, error) {
	return nil, 0, nil
}

func (m *syncMockWorkoutRepo) BulkCreateWorkouts(_ context.Context, _ []*entities.Workout) error {
	return nil
}

func (m *syncMockWorkoutRepo) ExistsByUserAndStartTime(_ context.Context, _ uuid.UUID, _ []time.Time) (map[time.Time]bool, error) {
	return map[time.Time]bool{}, nil
}

func (m *syncMockWorkoutRepo) GetLastByRoutineAndUser(_ context.Context, _, _ uuid.UUID) (*entities.Workout, error) {
	return nil, nil
}

type syncMockExerciseRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		userId    uuid.UUID
		userType  string
	}
}

func (m *syncMockExerciseRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.userId = userId
	m.syncCalledWith.userType = userType
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, userId, userType)
	}
	return []entities.Exercise{}, nil
}

func (m *syncMockExerciseRepo) CreateExercise(ctx context.Context, exercise *entities.Exercise) error {
	return nil
}

func (m *syncMockExerciseRepo) GetExercise(ctx context.Context, id uuid.UUID) (*entities.Exercise, error) {
	return nil, nil
}

func (m *syncMockExerciseRepo) UpdateExercise(ctx context.Context, exercise *entities.Exercise) error {
	return nil
}

func (m *syncMockExerciseRepo) DeleteExercise(ctx context.Context, id uuid.UUID) error {
	return nil
}

type syncMockSetRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Set, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		chunk     int
		isDeleted *bool
		userId    uuid.UUID
		userType  string
	}
}

func (m *syncMockSetRepo) Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Set, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.userId = userId
	m.syncCalledWith.userType = userType
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, chunk, isDeleted, userId, userType)
	}
	return []entities.Set{}, nil
}

func (m *syncMockSetRepo) CreateSet(ctx context.Context, set *entities.Set) error {
	return nil
}

func (m *syncMockSetRepo) GetSet(ctx context.Context, id uuid.UUID) (*entities.Set, error) {
	return nil, nil
}

func (m *syncMockSetRepo) UpdateSet(ctx context.Context, set *entities.Set) error {
	return nil
}

func (m *syncMockSetRepo) DeleteSet(ctx context.Context, id uuid.UUID) error {
	return nil
}

type syncMockCurrentUserService struct {
	getFunc                 func(ctx context.Context) (*shared.CurrentUser, error)
	getCurrentTrainerFunc   func(ctx context.Context) (*entities.Trainer, error)
	getCurrentClientFunc    func(ctx context.Context) (*entities.Client, error)
	getCalled               bool
	getCurrentTrainerCalled bool
	getCurrentClientCalled  bool
}

func (m *syncMockCurrentUserService) Get(ctx context.Context) (*shared.CurrentUser, error) {
	m.getCalled = true
	if m.getFunc != nil {
		return m.getFunc(ctx)
	}
	return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
}

func (m *syncMockCurrentUserService) GetCurrentTrainer(ctx context.Context) (*entities.Trainer, error) {
	m.getCurrentTrainerCalled = true
	if m.getCurrentTrainerFunc != nil {
		return m.getCurrentTrainerFunc(ctx)
	}
	return &entities.Trainer{Id: uuid.New()}, nil
}

func (m *syncMockCurrentUserService) GetCurrentClient(ctx context.Context) (*entities.Client, error) {
	m.getCurrentClientCalled = true
	if m.getCurrentClientFunc != nil {
		return m.getCurrentClientFunc(ctx)
	}
	return &entities.Client{Id: uuid.New()}, nil
}

// TestSyncTrainers tests the SyncTrainers method
func TestSyncService_SyncTrainers_Success(t *testing.T) {
	trainerID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockTrainerRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool) ([]entities.Trainer, error) {
			return []entities.Trainer{
				{Id: trainerID, FirstName: "John", LastName: "Doe"},
			}, nil
		},
	}

	accountID := uuid.New()
	logger := &syncTestLogger{}
	svc := &SyncService{
		trainersRepo: repo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.ClientAccount}, nil
			},
		},
		logger: logger,
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, trainerID, result[0].Id)
	assert.Equal(t, "John", result[0].FirstName)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, updatedAt, repo.syncCalledWith.updatedAt)
	assert.Equal(t, 50, repo.syncCalledWith.chunk)
	assert.Equal(t, &isDeleted, repo.syncCalledWith.isDeleted)
}

func TestSyncService_SyncTrainers_IncludesVerifiedFeaturedBadges(t *testing.T) {
	verifiedID := uuid.New()
	featuredID := uuid.New()
	plainID := uuid.New()

	repo := &syncMockTrainerRepo{
		syncFunc: func(ctx context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
			return []entities.Trainer{
				{Id: verifiedID, FirstName: "Vera"},
				{Id: featuredID, FirstName: "Fred"},
				{Id: plainID, FirstName: "Pat"},
			}, nil
		},
	}

	profileRepo := &stubProfileRepo{
		byTrainerIds: map[uuid.UUID]*entities.TrainerProfile{
			verifiedID: {TrainerId: verifiedID, IsVerified: true},
			featuredID: {TrainerId: featuredID, IsFeatured: true},
			// plainID has no profile -> badges default false
		},
	}

	accountID := uuid.New()
	svc := &SyncService{
		trainersRepo: repo,
		profileRepo:  profileRepo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.ClientAccount}, nil
			},
		},
		logger: &syncTestLogger{},
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{Chunk: 50})

	require.NoError(t, err)
	require.Len(t, result, 3)

	byID := map[uuid.UUID]dtos.TrainerDto{}
	for _, dto := range result {
		byID[dto.Id] = dto
	}

	assert.True(t, byID[verifiedID].IsVerified)
	assert.False(t, byID[verifiedID].IsFeatured)
	assert.True(t, byID[featuredID].IsFeatured)
	assert.False(t, byID[featuredID].IsVerified)
	assert.False(t, byID[plainID].IsVerified)
	assert.False(t, byID[plainID].IsFeatured)
}

func TestSyncService_SyncTrainers_BadgeLoadErrorDoesNotFail(t *testing.T) {
	trainerID := uuid.New()
	repo := &syncMockTrainerRepo{
		syncFunc: func(ctx context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
			return []entities.Trainer{{Id: trainerID, FirstName: "John"}}, nil
		},
	}
	profileRepo := &stubProfileRepo{byTrainerErr: errors.New("db down")}

	accountID := uuid.New()
	svc := &SyncService{
		trainersRepo: repo,
		profileRepo:  profileRepo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.ClientAccount}, nil
			},
		},
		logger: &syncTestLogger{},
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{Chunk: 50})

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.False(t, result[0].IsVerified)
	assert.False(t, result[0].IsFeatured)
}

func TestSyncService_SyncTrainers_EmptyResults(t *testing.T) {
	repo := &syncMockTrainerRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Trainer, error) {
			return []entities.Trainer{}, nil
		},
	}

	accountID := uuid.New()
	logger := &syncTestLogger{}
	svc := &SyncService{
		trainersRepo: repo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.ClientAccount}, nil
			},
		},
		logger: logger,
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncTrainers_InvalidChunkSize(t *testing.T) {
	repo := &syncMockTrainerRepo{}
	accountID := uuid.New()
	logger := &syncTestLogger{}
	svc := &SyncService{
		trainersRepo: repo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.ClientAccount}, nil
			},
		},
		logger: logger,
	}

	tests := []struct {
		name    string
		chunk   int
		wantErr bool
		errCode string
	}{
		{
			name:    "chunk size zero",
			chunk:   0,
			wantErr: true,
			errCode: apperrors.ErrInvalidRequestFormat,
		},
		{
			name:    "chunk size negative",
			chunk:   -1,
			wantErr: true,
			errCode: apperrors.ErrInvalidRequestFormat,
		},
		{
			name:    "chunk size too large",
			chunk:   1001,
			wantErr: true,
			errCode: apperrors.ErrInvalidRequestFormat,
		},
		{
			name:    "valid chunk size",
			chunk:   500,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
				Chunk: tt.chunk,
			})

			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, result)
				var appErr *apperrors.AppError
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, tt.errCode, appErr.Code)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
			}
		})
	}
}

func TestSyncService_SyncTrainers_RepositoryError(t *testing.T) {
	dbErr := errors.New("database connection failed")
	repo := &syncMockTrainerRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Trainer, error) {
			return nil, dbErr
		},
	}

	accountID := uuid.New()
	logger := &syncTestLogger{}
	svc := &SyncService{
		trainersRepo: repo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.ClientAccount}, nil
			},
		},
		logger: logger,
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

func TestSyncService_SyncTrainers_InternalTrainerVisibility(t *testing.T) {
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	internalTrainerID := uuid.New()
	publicTrainerID := uuid.New()
	accountID := uuid.New()

	tests := []struct {
		name            string
		canViewInternal bool
		wantDeleted     bool
		wantFirstName   string
	}{
		{
			name:            "normal account receives internal trainer as tombstone",
			canViewInternal: false,
			wantDeleted:     true,
			wantFirstName:   "",
		},
		{
			name:            "tester account receives internal trainer details",
			canViewInternal: true,
			wantDeleted:     false,
			wantFirstName:   "Internal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &syncMockTrainerRepo{
				syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool) ([]entities.Trainer, error) {
					return []entities.Trainer{
						{Id: publicTrainerID, FirstName: "Public", LastName: "Trainer", UpdatedAt: updatedAt},
						{Id: internalTrainerID, FirstName: "Internal", LastName: "Trainer", IsInternal: true, UpdatedAt: updatedAt},
					}, nil
				},
			}
			svc := &SyncService{
				trainersRepo: repo,
				accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
				currentUserService: &syncMockCurrentUserService{
					getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
						return &shared.CurrentUser{
							Id:                      accountID,
							Type:                    entities.ClientAccount,
							CanViewInternalTrainers: tt.canViewInternal,
						}, nil
					},
				},
				logger: &syncTestLogger{},
			}

			result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
				UpdatedAt: updatedAt,
				Chunk:     50,
			})

			require.NoError(t, err)
			require.Len(t, result, 2)
			assert.Equal(t, publicTrainerID, result[0].Id)
			assert.False(t, result[0].IsDeleted)
			assert.Equal(t, internalTrainerID, result[1].Id)
			assert.Equal(t, tt.wantDeleted, result[1].IsDeleted)
			assert.Equal(t, tt.wantFirstName, result[1].FirstName)
			assert.True(t, result[1].IsInternal)
		})
	}
}

func TestSyncService_SyncTrainers_CurrentUserError(t *testing.T) {
	userErr := errors.New("current user service failed")
	repo := &syncMockTrainerRepo{}
	accountID := uuid.New()
	logger := &syncTestLogger{}
	svc := &SyncService{
		trainersRepo: repo,
		accountRepo:  &syncMockAccountRepo{account: &entities.Account{Id: accountID}},
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return nil, userErr
			},
		},
		logger: logger,
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncTrainers_DoesNotFetchAccount(t *testing.T) {
	accountID := uuid.New()
	accountRepo := &syncMockAccountRepo{err: errors.New("account lookup should not be used")}
	repo := &syncMockTrainerRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Trainer, error) {
			return []entities.Trainer{}, nil
		},
	}
	logger := &syncTestLogger{}
	svc := &SyncService{
		trainersRepo: repo,
		accountRepo:  accountRepo,
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: accountID, Type: entities.TrainerAccount}, nil
			},
		},
		logger: logger,
	}

	result, err := svc.SyncTrainers(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, accountRepo.getByIDCalled)
}

func TestSyncService_SyncPortfolios_IncludesCoverImage(t *testing.T) {
	trainerID := uuid.New()
	accountID := uuid.New()

	profileRepo := &stubProfileRepo{
		syncProfiles: []entities.TrainerProfile{
			{TrainerId: trainerID, Slug: "john-doe"},
		},
	}
	trainerRepo := &syncMockTrainerRepo{
		getByIdsFunc: func(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
			return []entities.Trainer{
				{
					Id: trainerID,
					Account: &entities.Account{
						Id: accountID,
						Assets: []entities.AccountAsset{
							{Type: valueobjects.AccountAssetTypeProfileImage, Url: "https://cdn.example.com/pic.jpg"},
							{Type: valueobjects.AccountAssetTypeCoverImage, Url: "https://cdn.example.com/cover.jpg"},
						},
					},
				},
			}, nil
		},
	}

	svc := &SyncService{
		profileRepo:   profileRepo,
		trainersRepo:  trainerRepo,
		tagAssignRepo: &stubTagAssignRepo{},
		logger:        &syncTestLogger{},
	}

	result, err := svc.SyncPortfolios(context.Background(), &commands.SyncCommand{Chunk: 50})

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "https://cdn.example.com/cover.jpg", result[0].CoverImageUrl)
}

// TestSyncClients tests the SyncClients method
func TestSyncService_SyncClients_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockClientRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, trainerIdParam uuid.UUID) ([]entities.Client, error) {
			assert.Equal(t, trainerID, trainerIdParam)
			return []entities.Client{
				{Id: clientID, FirstName: "Jane", LastName: "Smith"},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getCurrentTrainerFunc: func(ctx context.Context) (*entities.Trainer, error) {
			return &entities.Trainer{Id: trainerID}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		clientsRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncClients(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, clientID, result[0].Id)
	assert.Equal(t, "Jane", result[0].FirstName)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, trainerID, repo.syncCalledWith.trainerId)
}

func TestSyncService_SyncClients_EmptyResults(t *testing.T) {
	trainerID := uuid.New()

	repo := &syncMockClientRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.Client, error) {
			return []entities.Client{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getCurrentTrainerFunc: func(ctx context.Context) (*entities.Trainer, error) {
			return &entities.Trainer{Id: trainerID}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		clientsRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncClients(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncClients_InvalidChunkSize(t *testing.T) {
	repo := &syncMockClientRepo{}
	currentUser := &syncMockCurrentUserService{
		getCurrentTrainerFunc: func(ctx context.Context) (*entities.Trainer, error) {
			return &entities.Trainer{Id: uuid.New()}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		clientsRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncClients(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncClients_TrainerNotFoundError(t *testing.T) {
	trainerErr := errors.New("trainer not found")

	repo := &syncMockClientRepo{}
	currentUser := &syncMockCurrentUserService{
		getCurrentTrainerFunc: func(ctx context.Context) (*entities.Trainer, error) {
			return nil, trainerErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		clientsRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncClients(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, trainerErr, err)
}

func TestSyncService_SyncClients_RepositoryError(t *testing.T) {
	trainerID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockClientRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.Client, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getCurrentTrainerFunc: func(ctx context.Context) (*entities.Trainer, error) {
			return &entities.Trainer{Id: trainerID}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		clientsRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncClients(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncTrainingContracts tests the SyncTrainingContracts method
func TestSyncService_SyncTrainingContracts_TrainerAccount_Success(t *testing.T) {
	trainerID := uuid.New()
	contractID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockTrainingContractRepo{
		syncTrainerFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, trainerIdParam uuid.UUID) ([]entities.TrainingContract, error) {
			assert.Equal(t, trainerID, trainerIdParam)
			return []entities.TrainingContract{
				{Id: contractID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		trainingContractRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncTrainingContracts(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, contractID, result[0].Id)
	assert.True(t, repo.syncTrainerCalled)
	assert.False(t, repo.syncClientCalled)
	assert.Equal(t, trainerID, repo.syncTrainerCalledWith.trainerId)
}

func TestSyncService_SyncTrainingContracts_ClientAccount_Success(t *testing.T) {
	clientID := uuid.New()
	contractID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockTrainingContractRepo{
		syncClientFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, clientIdParam uuid.UUID) ([]entities.TrainingContract, error) {
			assert.Equal(t, clientID, clientIdParam)
			return []entities.TrainingContract{
				{Id: contractID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		trainingContractRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncTrainingContracts(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, contractID, result[0].Id)
	assert.True(t, repo.syncClientCalled)
	assert.False(t, repo.syncTrainerCalled)
	assert.Equal(t, clientID, repo.syncClientCalledWith.clientId)
}

func TestSyncService_SyncTrainingContracts_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockTrainingContractRepo{
		syncTrainerFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.TrainingContract, error) {
			return []entities.TrainingContract{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		trainingContractRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncTrainingContracts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncTrainingContracts_InvalidChunkSize(t *testing.T) {
	repo := &syncMockTrainingContractRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		trainingContractRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncTrainingContracts(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncTrainingContracts_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockTrainingContractRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		trainingContractRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncTrainingContracts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncTrainingContracts_RepositoryError(t *testing.T) {
	trainerID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockTrainingContractRepo{
		syncTrainerFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, trainerId uuid.UUID) ([]entities.TrainingContract, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		trainingContractRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncTrainingContracts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncChats tests the SyncChats method
func TestSyncService_SyncChats_Success(t *testing.T) {
	userID := uuid.New()
	chatID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockChatRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, participantId uuid.UUID) ([]entities.Chat, error) {
			assert.Equal(t, userID, participantId)
			return []entities.Chat{
				{Id: chatID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncChats(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, chatID, result[0].Id)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userID, repo.syncCalledWith.participantId)
}

func TestSyncService_SyncChats_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockChatRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, participantId uuid.UUID) ([]entities.Chat, error) {
			return []entities.Chat{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncChats(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncChats_InvalidChunkSize(t *testing.T) {
	repo := &syncMockChatRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncChats(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncChats_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockChatRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncChats(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncChats_RepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockChatRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, participantId uuid.UUID) ([]entities.Chat, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncChats(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncMessages tests the SyncMessages method
func TestSyncService_SyncMessages_Success(t *testing.T) {
	chatID := uuid.New()
	messageID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockMessageRepo{
		syncFunc: func(ctx context.Context, chatIdParam uuid.UUID, updatedAtParam time.Time, chunk int, isDeletedParam *bool) ([]entities.Message, error) {
			assert.Equal(t, chatID, chatIdParam)
			return []entities.Message{
				{Id: messageID},
			}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		messagesRepo: repo,
		logger:       logger,
	}

	result, err := svc.SyncMessages(context.Background(), &commands.SyncMessagesCommand{
		ChatId:    chatID,
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, messageID, result[0].Id)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, chatID, repo.syncCalledWith.chatId)
}

func TestSyncService_SyncMessages_EmptyResults(t *testing.T) {
	chatID := uuid.New()

	repo := &syncMockMessageRepo{
		syncFunc: func(ctx context.Context, chatId uuid.UUID, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Message, error) {
			return []entities.Message{}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		messagesRepo: repo,
		logger:       logger,
	}

	result, err := svc.SyncMessages(context.Background(), &commands.SyncMessagesCommand{
		ChatId: chatID,
		Chunk:  50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncMessages_InvalidChunkSize(t *testing.T) {
	chatID := uuid.New()

	repo := &syncMockMessageRepo{}
	logger := &syncTestLogger{}
	svc := &SyncService{
		messagesRepo: repo,
		logger:       logger,
	}

	result, err := svc.SyncMessages(context.Background(), &commands.SyncMessagesCommand{
		ChatId: chatID,
		Chunk:  0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncMessages_RepositoryError(t *testing.T) {
	chatID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockMessageRepo{
		syncFunc: func(ctx context.Context, chatId uuid.UUID, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Message, error) {
			return nil, dbErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		messagesRepo: repo,
		logger:       logger,
	}

	result, err := svc.SyncMessages(context.Background(), &commands.SyncMessagesCommand{
		ChatId: chatID,
		Chunk:  50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestInitSyncChats tests the InitSyncChats method
func TestSyncService_InitSyncChats_Success(t *testing.T) {
	userID := uuid.New()
	chatID := uuid.New()
	messageID := uuid.New()

	chatRepo := &syncMockChatRepo{
		getAllFunc: func(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
			assert.Equal(t, userID, participantId)
			return []entities.Chat{
				{Id: chatID},
			}, nil
		},
	}

	messageRepo := &syncMockMessageRepo{
		getOlderMessagesFunc: func(ctx context.Context, chatIdParam uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error) {
			assert.Equal(t, chatID, chatIdParam)
			return []entities.Message{
				{Id: messageID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           chatRepo,
		messagesRepo:       messageRepo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.InitSyncChats(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, chatID, result[0].Id)
	assert.True(t, chatRepo.getAllCalled)
	assert.True(t, messageRepo.getOlderMessagesCalled)
	assert.Equal(t, userID, chatRepo.getAllCalledWith.participantId)
}

func TestSyncService_InitSyncChats_EmptyResults(t *testing.T) {
	userID := uuid.New()

	chatRepo := &syncMockChatRepo{
		getAllFunc: func(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
			return []entities.Chat{}, nil
		},
	}

	messageRepo := &syncMockMessageRepo{}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           chatRepo,
		messagesRepo:       messageRepo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.InitSyncChats(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_InitSyncChats_MultipleChats(t *testing.T) {
	userID := uuid.New()
	chatID1 := uuid.New()
	chatID2 := uuid.New()
	messageID1 := uuid.New()
	messageID2 := uuid.New()

	chatRepo := &syncMockChatRepo{
		getAllFunc: func(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
			return []entities.Chat{
				{Id: chatID1},
				{Id: chatID2},
			}, nil
		},
	}

	messageRepo := &syncMockMessageRepo{
		getOlderMessagesFunc: func(ctx context.Context, chatId uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error) {
			if chatId == chatID1 {
				return []entities.Message{{Id: messageID1}}, nil
			}
			return []entities.Message{{Id: messageID2}}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           chatRepo,
		messagesRepo:       messageRepo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.InitSyncChats(context.Background())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 2)
}

func TestSyncService_InitSyncChats_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	chatRepo := &syncMockChatRepo{}
	messageRepo := &syncMockMessageRepo{}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           chatRepo,
		messagesRepo:       messageRepo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.InitSyncChats(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_InitSyncChats_ChatRepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	chatRepo := &syncMockChatRepo{
		getAllFunc: func(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
			return nil, dbErr
		},
	}

	messageRepo := &syncMockMessageRepo{}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           chatRepo,
		messagesRepo:       messageRepo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.InitSyncChats(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrChatNotFound, appErr.Code)
}

func TestSyncService_InitSyncChats_MessageRepositoryError(t *testing.T) {
	userID := uuid.New()
	chatID := uuid.New()
	dbErr := errors.New("database connection failed")

	chatRepo := &syncMockChatRepo{
		getAllFunc: func(ctx context.Context, participantId uuid.UUID, isDeleted *bool) ([]entities.Chat, error) {
			return []entities.Chat{
				{Id: chatID},
			}, nil
		},
	}

	messageRepo := &syncMockMessageRepo{
		getOlderMessagesFunc: func(ctx context.Context, chatId uuid.UUID, lastMessageCreatedAt time.Time) ([]entities.Message, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		chatRepo:           chatRepo,
		messagesRepo:       messageRepo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.InitSyncChats(context.Background())

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncExerciseTemplates tests the SyncExerciseTemplates method
func TestSyncService_SyncExerciseTemplates_Success(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockExerciseTemplateRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, userIdParam uuid.UUID) ([]entities.ExerciseTemplate, error) {
			assert.Equal(t, userID, userIdParam)
			return []entities.ExerciseTemplate{
				{
					Id:            templateID,
					DescriptionEn: "Bench press description",
					DescriptionHr: "Opis bench pressa",
				},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseTemplateRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncExerciseTemplates(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, templateID, result[0].ID)
	assert.Equal(t, "Bench press description", result[0].DescriptionEn)
	assert.Equal(t, "Opis bench pressa", result[0].DescriptionHr)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userID, repo.syncCalledWith.userId)
}

func TestSyncService_SyncExerciseTemplates_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockExerciseTemplateRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, error) {
			return []entities.ExerciseTemplate{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseTemplateRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncExerciseTemplates(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncExerciseTemplates_InvalidChunkSize(t *testing.T) {
	repo := &syncMockExerciseTemplateRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseTemplateRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncExerciseTemplates(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncExerciseTemplates_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockExerciseTemplateRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseTemplateRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncExerciseTemplates(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncExerciseTemplates_RepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockExerciseTemplateRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.ExerciseTemplate, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseTemplateRepo: repo,
		currentUserService:   currentUser,
		logger:               logger,
	}

	result, err := svc.SyncExerciseTemplates(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncRoutines tests the SyncRoutines method
func TestSyncService_SyncRoutines_TrainerAccount_Success(t *testing.T) {
	userID := uuid.New()
	routineID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockRoutineRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Routine, error) {
			assert.Equal(t, userID, userIdParam)
			assert.Equal(t, "trainer", userTypeParam)
			return []entities.Routine{
				{Id: routineID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		routineRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, routineID, result[0].ID)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userID, repo.syncCalledWith.userId)
	assert.Equal(t, "trainer", repo.syncCalledWith.userType)
}

func TestSyncService_SyncRoutines_ClientAccount_Success(t *testing.T) {
	userID := uuid.New()
	routineID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockRoutineRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Routine, error) {
			assert.Equal(t, userID, userIdParam)
			assert.Equal(t, "client", userTypeParam)
			return []entities.Routine{
				{Id: routineID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		routineRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, routineID, result[0].ID)
	assert.Equal(t, "client", repo.syncCalledWith.userType)
}

func TestSyncService_SyncRoutines_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockRoutineRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error) {
			return []entities.Routine{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		routineRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncRoutines_InvalidChunkSize(t *testing.T) {
	repo := &syncMockRoutineRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		routineRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncRoutines_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockRoutineRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		routineRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncRoutines_RepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockRoutineRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Routine, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		routineRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncRoutines(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncWorkouts tests the SyncWorkouts method
func TestSyncService_SyncWorkouts_TrainerAccount_Success(t *testing.T) {
	userID := uuid.New()
	workoutID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockWorkoutRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Workout, error) {
			assert.Equal(t, userID, userIdParam)
			assert.Equal(t, "trainer", userTypeParam)
			return []entities.Workout{
				{Id: workoutID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		workoutRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncWorkouts(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, workoutID, result[0].ID)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userID, repo.syncCalledWith.userId)
	assert.Equal(t, "trainer", repo.syncCalledWith.userType)
}

func TestSyncService_SyncWorkouts_ClientAccount_Success(t *testing.T) {
	userID := uuid.New()
	workoutID := uuid.New()

	repo := &syncMockWorkoutRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Workout, error) {
			assert.Equal(t, "client", userTypeParam)
			return []entities.Workout{
				{Id: workoutID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		workoutRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncWorkouts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, "client", repo.syncCalledWith.userType)
}

func TestSyncService_SyncWorkouts_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockWorkoutRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Workout, error) {
			return []entities.Workout{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		workoutRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncWorkouts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncWorkouts_InvalidChunkSize(t *testing.T) {
	repo := &syncMockWorkoutRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		workoutRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncWorkouts(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncWorkouts_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockWorkoutRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		workoutRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncWorkouts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncWorkouts_RepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockWorkoutRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Workout, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		workoutRepo:        repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncWorkouts(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncExercises tests the SyncExercises method
func TestSyncService_SyncExercises_TrainerAccount_Success(t *testing.T) {
	userID := uuid.New()
	exerciseID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockExerciseRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Exercise, error) {
			assert.Equal(t, userID, userIdParam)
			assert.Equal(t, "trainer", userTypeParam)
			return []entities.Exercise{
				{Id: exerciseID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseRepo:       repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, exerciseID, result[0].ID)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userID, repo.syncCalledWith.userId)
	assert.Equal(t, "trainer", repo.syncCalledWith.userType)
}

func TestSyncService_SyncExercises_ClientAccount_Success(t *testing.T) {
	userID := uuid.New()
	exerciseID := uuid.New()

	repo := &syncMockExerciseRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Exercise, error) {
			assert.Equal(t, "client", userTypeParam)
			return []entities.Exercise{
				{Id: exerciseID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseRepo:       repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, "client", repo.syncCalledWith.userType)
}

func TestSyncService_SyncExercises_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockExerciseRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error) {
			return []entities.Exercise{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseRepo:       repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncExercises_InvalidChunkSize(t *testing.T) {
	repo := &syncMockExerciseRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseRepo:       repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncExercises_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockExerciseRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseRepo:       repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncExercises_RepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockExerciseRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Exercise, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		exerciseRepo:       repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncExercises(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

// TestSyncSets tests the SyncSets method
func TestSyncService_SyncSets_TrainerAccount_Success(t *testing.T) {
	userID := uuid.New()
	setID := uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false

	repo := &syncMockSetRepo{
		syncFunc: func(ctx context.Context, updatedAtParam time.Time, chunk int, isDeletedParam *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Set, error) {
			assert.Equal(t, userID, userIdParam)
			assert.Equal(t, "trainer", userTypeParam)
			return []entities.Set{
				{Id: setID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		setRepo:            repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncSets(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, setID, result[0].Id)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userID, repo.syncCalledWith.userId)
	assert.Equal(t, "trainer", repo.syncCalledWith.userType)
}

func TestSyncService_SyncSets_ClientAccount_Success(t *testing.T) {
	userID := uuid.New()
	setID := uuid.New()

	repo := &syncMockSetRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userIdParam uuid.UUID, userTypeParam string) ([]entities.Set, error) {
			assert.Equal(t, "client", userTypeParam)
			return []entities.Set{
				{Id: setID},
			}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.ClientAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		setRepo:            repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncSets(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 1)
	assert.Equal(t, "client", repo.syncCalledWith.userType)
}

func TestSyncService_SyncSets_EmptyResults(t *testing.T) {
	userID := uuid.New()

	repo := &syncMockSetRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Set, error) {
			return []entities.Set{}, nil
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		setRepo:            repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncSets(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 0)
}

func TestSyncService_SyncSets_InvalidChunkSize(t *testing.T) {
	repo := &syncMockSetRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		setRepo:            repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncSets(context.Background(), &commands.SyncCommand{
		Chunk: 0,
	})

	require.Error(t, err)
	require.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestSyncService_SyncSets_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockSetRepo{}
	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return nil, userErr
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		setRepo:            repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncSets(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, userErr, err)
}

func TestSyncService_SyncSets_RepositoryError(t *testing.T) {
	userID := uuid.New()
	dbErr := errors.New("database connection failed")

	repo := &syncMockSetRepo{
		syncFunc: func(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool, userId uuid.UUID, userType string) ([]entities.Set, error) {
			return nil, dbErr
		},
	}

	currentUser := &syncMockCurrentUserService{
		getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
			return &shared.CurrentUser{Id: userID, Type: entities.TrainerAccount}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		setRepo:            repo,
		currentUserService: currentUser,
		logger:             logger,
	}

	result, err := svc.SyncSets(context.Background(), &commands.SyncCommand{
		Chunk: 50,
	})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, dbErr, err)
}

type syncMockPersonalRecordRepo struct {
	syncFunc       func(ctx context.Context, updatedAt time.Time, lastId *uuid.UUID, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.PersonalRecord, error)
	syncCalled     bool
	syncCalledWith struct {
		updatedAt time.Time
		lastId    *uuid.UUID
		chunk     int
		isDeleted *bool
		userId    uuid.UUID
	}
}

func (m *syncMockPersonalRecordRepo) CreateMany(_ context.Context, _ []*entities.PersonalRecord) error {
	return nil
}

func (m *syncMockPersonalRecordRepo) GetCurrentBests(_ context.Context, _ uuid.UUID, _ []uuid.UUID) ([]entities.PersonalRecord, error) {
	return nil, nil
}

func (m *syncMockPersonalRecordRepo) GetAllCurrentBests(_ context.Context, _ uuid.UUID) ([]entities.PersonalRecord, error) {
	return nil, nil
}

func (m *syncMockPersonalRecordRepo) Sync(ctx context.Context, updatedAt time.Time, lastId *uuid.UUID, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.PersonalRecord, error) {
	m.syncCalled = true
	m.syncCalledWith.updatedAt = updatedAt
	m.syncCalledWith.lastId = lastId
	m.syncCalledWith.chunk = chunk
	m.syncCalledWith.isDeleted = isDeleted
	m.syncCalledWith.userId = userId
	if m.syncFunc != nil {
		return m.syncFunc(ctx, updatedAt, lastId, chunk, isDeleted, userId)
	}
	return []entities.PersonalRecord{}, nil
}

func TestSyncService_SyncPersonalRecords_Success(t *testing.T) {
	userId, recordId, lastId := uuid.New(), uuid.New(), uuid.New()
	updatedAt := time.Now().UTC().Add(-1 * time.Hour)
	isDeleted := false
	load := 100000

	repo := &syncMockPersonalRecordRepo{
		syncFunc: func(_ context.Context, _ time.Time, _ *uuid.UUID, _ int, _ *bool, _ uuid.UUID) ([]entities.PersonalRecord, error) {
			return []entities.PersonalRecord{
				{Id: recordId, UserId: userId, RecordType: valueobjects.RecordHeaviestLoad, LoadInGrams: &load},
			}, nil
		},
	}

	logger := &syncTestLogger{}
	svc := &SyncService{
		personalRecordRepo: repo,
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}, nil
			},
		},
		logger: logger,
	}

	result, err := svc.SyncPersonalRecords(context.Background(), &commands.SyncCommand{
		UpdatedAt: updatedAt,
		Chunk:     50,
		IsDeleted: &isDeleted,
		LastId:    &lastId,
	})

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, recordId, result[0].Id)
	assert.True(t, repo.syncCalled)
	assert.Equal(t, userId, repo.syncCalledWith.userId)
	assert.Equal(t, &lastId, repo.syncCalledWith.lastId)
	assert.Equal(t, 50, repo.syncCalledWith.chunk)
}

func TestSyncService_SyncPersonalRecords_UserNotFoundError(t *testing.T) {
	userErr := errors.New("user not found")

	repo := &syncMockPersonalRecordRepo{}
	svc := &SyncService{
		personalRecordRepo: repo,
		currentUserService: &syncMockCurrentUserService{
			getFunc: func(ctx context.Context) (*shared.CurrentUser, error) {
				return nil, userErr
			},
		},
		logger: &syncTestLogger{},
	}

	result, err := svc.SyncPersonalRecords(context.Background(), &commands.SyncCommand{Chunk: 50})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.False(t, repo.syncCalled)
}
func (m *syncMockTrainingContractRepo) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (m *syncMockTrainingContractRepo) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (m *syncMockTrainingContractRepo) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
