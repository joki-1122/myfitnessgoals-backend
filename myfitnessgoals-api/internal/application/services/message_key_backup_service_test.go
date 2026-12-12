package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

func TestMessageKeyBackupService_SaveValidation(t *testing.T) {
	svc := &MessageKeyBackupService{
		currentUserService: &messageKeyBackupCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New()}},
		repo:               &messageKeyBackupRepoStub{},
		logger:             &messageKeyBackupTestLogger{},
	}

	tests := []struct {
		name    string
		command *commands.CreateMessageKeyBackupCommand
	}{
		{
			name:    "nil command",
			command: nil,
		},
		{
			name:    "missing wrapped key",
			command: &commands.CreateMessageKeyBackupCommand{WrappingAlgorithm: "alg"},
		},
		{
			name:    "missing algorithm",
			command: &commands.CreateMessageKeyBackupCommand{WrappedKey: "key"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.Save(context.Background(), tt.command)
			require.Nil(t, result)
			var appErr *apperrors.AppError
			assert.ErrorAs(t, err, &appErr)
		})
	}
}

func TestMessageKeyBackupService_Save_Success(t *testing.T) {
	userID := uuid.New()
	repo := &messageKeyBackupRepoStub{}
	svc := &MessageKeyBackupService{
		currentUserService: &messageKeyBackupCurrentUserStub{user: &shared.CurrentUser{Id: userID}},
		repo:               repo,
		logger:             &messageKeyBackupTestLogger{},
	}

	cmd := &commands.CreateMessageKeyBackupCommand{
		WrappedKey:        "  base64==  ",
		WrappingAlgorithm: " rsa  ",
		KeyVersion:        0,
	}

	result, err := svc.Save(context.Background(), cmd)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "base64==", result.WrappedKey)
	assert.Equal(t, "rsa", result.WrappingAlgorithm)
	assert.Equal(t, 1, result.KeyVersion)
	assert.Equal(t, result.Id, repo.saved.Id)
	assert.Equal(t, result.WrappedKey, repo.saved.WrappedKey)
	assert.Equal(t, userID, repo.saved.AccountId)

	// Verify Get returns persisted DTO
	getResult, err := svc.Get(context.Background())
	require.NoError(t, err)
	assert.Equal(t, result.Id, getResult.Id)
}

func TestMessageKeyBackupService_SaveRepoErrors(t *testing.T) {
	userID := uuid.New()
	repo := &messageKeyBackupRepoStub{saveErr: errors.New("db fail")}
	svc := &MessageKeyBackupService{
		currentUserService: &messageKeyBackupCurrentUserStub{user: &shared.CurrentUser{Id: userID}},
		repo:               repo,
		logger:             &messageKeyBackupTestLogger{},
	}

	_, err := svc.Save(context.Background(), &commands.CreateMessageKeyBackupCommand{
		WrappedKey:        "key",
		WrappingAlgorithm: "alg",
		KeyVersion:        1,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db fail")
}

func TestMessageKeyBackupService_GetErrors(t *testing.T) {
	repo := &messageKeyBackupRepoStub{getErr: errors.New("fetch error")}
	svc := &MessageKeyBackupService{
		currentUserService: &messageKeyBackupCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New()}},
		repo:               repo,
		logger:             &messageKeyBackupTestLogger{},
	}

	result, err := svc.Get(context.Background())
	require.Nil(t, result)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "fetch error")
}

type messageKeyBackupCurrentUserStub struct {
	user *shared.CurrentUser
	err  error
}

func (s *messageKeyBackupCurrentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	return s.user, s.err
}

func (s *messageKeyBackupCurrentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return nil, s.err
}

func (s *messageKeyBackupCurrentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, s.err
}

type messageKeyBackupRepoStub struct {
	saved   *entities.MessageKeyBackup
	stored  *entities.MessageKeyBackup
	saveErr error
	getErr  error
}

func (r *messageKeyBackupRepoStub) Save(_ context.Context, backup *entities.MessageKeyBackup) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saved = backup
	if r.stored == nil {
		r.stored = backup
	}
	return nil
}

func (r *messageKeyBackupRepoStub) GetByAccountID(_ context.Context, _ uuid.UUID) (*entities.MessageKeyBackup, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.stored, nil
}

var _ repositories.MessageKeyBackupRepository = (*messageKeyBackupRepoStub)(nil)

type messageKeyBackupTestLogger struct{}

func (l *messageKeyBackupTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *messageKeyBackupTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *messageKeyBackupTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *messageKeyBackupTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *messageKeyBackupTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *messageKeyBackupTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *messageKeyBackupTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *messageKeyBackupTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *messageKeyBackupTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }
