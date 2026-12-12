package services

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

// --- Stubs ---

type exTemplateRepoStub struct {
	template     *entities.ExerciseTemplate
	templates    []entities.ExerciseTemplate
	totalItems   int64
	getErr       error
	createErr    error
	updateErr    error
	deleteErr    error
	paginatedErr error
	created      *entities.ExerciseTemplate
	updated      *entities.ExerciseTemplate
	deletedID    uuid.UUID
}

func (r *exTemplateRepoStub) CreateTemplate(_ context.Context, template *entities.ExerciseTemplate) error {
	r.created = template
	return r.createErr
}

func (r *exTemplateRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, error) {
	return nil, nil
}

func (r *exTemplateRepoStub) GetTemplate(_ context.Context, _ uuid.UUID) (*entities.ExerciseTemplate, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.template, nil
}

func (r *exTemplateRepoStub) UpdateTemplate(_ context.Context, template *entities.ExerciseTemplate) error {
	r.updated = template
	return r.updateErr
}

func (r *exTemplateRepoStub) DeleteTemplate(_ context.Context, id uuid.UUID) error {
	r.deletedID = id
	return r.deleteErr
}

func (r *exTemplateRepoStub) UpdateTemplateImage(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (r *exTemplateRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	if r.paginatedErr != nil {
		return nil, 0, r.paginatedErr
	}
	return r.templates, r.totalItems, nil
}

func (r *exTemplateRepoStub) GetPaginatedAdmin(_ context.Context, _, _ int, _, _, _ string) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (r *exTemplateRepoStub) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (r *exTemplateRepoStub) FindByIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
}

var _ repositories.ExerciseTemplateRepository = (*exTemplateRepoStub)(nil)

type exTemplateCurrentUserStub struct {
	user          *shared.CurrentUser
	trainer       *entities.Trainer
	client        *entities.Client
	getErr        error
	getTrainerErr error
	getClientErr  error
}

func (c *exTemplateCurrentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	return c.user, nil
}

func (c *exTemplateCurrentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	if c.getTrainerErr != nil {
		return nil, c.getTrainerErr
	}
	return c.trainer, nil
}

func (c *exTemplateCurrentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	if c.getClientErr != nil {
		return nil, c.getClientErr
	}
	return c.client, nil
}

type exTemplateNotifStub struct {
	silentSyncCalled bool
	silentSyncTarget string
	silentSyncIDs    uuid.UUIDs
}

func (n *exTemplateNotifStub) SilentSync(_ context.Context, ids uuid.UUIDs, targets ...string) error {
	n.silentSyncCalled = true
	n.silentSyncIDs = ids
	if len(targets) > 0 {
		n.silentSyncTarget = targets[0]
	}
	return nil
}

func (n *exTemplateNotifStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *exTemplateNotifStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *exTemplateNotifStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *exTemplateNotifStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *exTemplateNotifStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

// --- Helpers ---

func validCreateCmd() *commands.CreateExerciseTemplateCommand {
	return &commands.CreateExerciseTemplateCommand{
		NameEn:                "Bench Press",
		NameHr:                "Benk pres",
		DescriptionEn:         "A compound chest exercise",
		DescriptionHr:         "Slozena vjezba za prsa",
		Link:                  "https://example.com/bench-press",
		Modality:              "weight_and_reps",
		PrimaryMuscleGroups:   []string{"chest"},
		SecondaryMuscleGroups: []string{"triceps"},
		Equipments:            []string{"barbell"},
	}
}

func validUpdateCmd(id uuid.UUID) *commands.UpdateExerciseTemplateCommand {
	return &commands.UpdateExerciseTemplateCommand{
		Id:                    id,
		NameEn:                "Incline Bench Press",
		NameHr:                "Kosi benk pres",
		DescriptionEn:         "Upper chest focused bench press",
		DescriptionHr:         "Benk pres za gornji dio prsa",
		Link:                  "https://example.com/incline-bench-press",
		Modality:              "weight_and_reps",
		PrimaryMuscleGroups:   []string{"chest"},
		SecondaryMuscleGroups: []string{"shoulders"},
		Equipments:            []string{"barbell"},
	}
}

func newService(repo *exTemplateRepoStub, current *exTemplateCurrentUserStub, notif *exTemplateNotifStub) *ExerciseTemplateService {
	return &ExerciseTemplateService{
		exerciseTemplateRepo: repo,
		notificationSvc:      notif,
		dashboardCache:       &noopDashboardCache{},
		current:              current,
		logger:               &testLogger{},
	}
}

func newTestUser() *shared.CurrentUser {
	return &shared.CurrentUser{
		Id:    uuid.New(),
		Type:  "trainer",
		Email: "trainer@example.com",
	}
}

// --- CreateExerciseTemplate Tests ---

func TestExerciseTemplateService_CreateExerciseTemplate(t *testing.T) {
	t.Run("Success_TriggersSilentSync", func(t *testing.T) {
		repo := &exTemplateRepoStub{}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validCreateCmd()
		id, err := svc.CreateExerciseTemplate(context.Background(), cmd)

		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, id)
		assert.NotNil(t, repo.created)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, uuid.UUIDs{user.Id}, notif.silentSyncIDs)
		assert.Equal(t, SyncEmailTemplates, notif.silentSyncTarget)
	})

	t.Run("CurrentUserError_ReturnsError", func(t *testing.T) {
		repo := &exTemplateRepoStub{}
		getErr := errors.New("unauthorized")
		current := &exTemplateCurrentUserStub{getErr: getErr}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validCreateCmd()
		id, err := svc.CreateExerciseTemplate(context.Background(), cmd)

		require.Equal(t, uuid.Nil, id)
		require.Error(t, err)
		assert.Equal(t, getErr, err)
		assert.False(t, notif.silentSyncCalled)
		assert.Nil(t, repo.created)
	})

	t.Run("EntityValidationError_ReturnsTranslatedError", func(t *testing.T) {
		repo := &exTemplateRepoStub{}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validCreateCmd()
		cmd.NameEn = "" // empty name triggers validation error

		id, err := svc.CreateExerciseTemplate(context.Background(), cmd)

		require.Equal(t, uuid.Nil, id)
		require.Error(t, err)
		assert.Nil(t, repo.created)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("RepoCreateError_ReturnsError", func(t *testing.T) {
		dbErr := errors.New("database error")
		repo := &exTemplateRepoStub{createErr: dbErr}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validCreateCmd()
		id, err := svc.CreateExerciseTemplate(context.Background(), cmd)

		require.Equal(t, uuid.Nil, id)
		require.Error(t, err)
		assert.Equal(t, dbErr, err)
		assert.False(t, notif.silentSyncCalled)
	})
}

// --- UpdateExerciseTemplate Tests ---

func TestExerciseTemplateService_UpdateExerciseTemplate(t *testing.T) {
	t.Run("Success_TriggersSilentSync", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{template: template}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validUpdateCmd(template.Id)
		err = svc.UpdateExerciseTemplate(context.Background(), cmd)

		require.NoError(t, err)
		assert.NotNil(t, repo.updated)
		assert.Equal(t, template.Id, repo.updated.Id)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, uuid.UUIDs{user.Id}, notif.silentSyncIDs)
		assert.Equal(t, SyncEmailTemplates, notif.silentSyncTarget)
	})

	t.Run("TemplateNotFound_ReturnsError", func(t *testing.T) {
		notFoundErr := errors.New("template not found")
		repo := &exTemplateRepoStub{getErr: notFoundErr}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validUpdateCmd(uuid.New())
		err := svc.UpdateExerciseTemplate(context.Background(), cmd)

		require.Error(t, err)
		assert.Equal(t, notFoundErr, err)
		assert.Nil(t, repo.updated)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("EntityUpdateValidationError_ReturnsTranslatedError", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{template: template}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validUpdateCmd(template.Id)
		cmd.NameEn = "" // empty name triggers validation error on Update

		err = svc.UpdateExerciseTemplate(context.Background(), cmd)

		require.Error(t, err)
		assert.Nil(t, repo.updated)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("RepoUpdateError_ReturnsError", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		updateErr := errors.New("database update error")
		repo := &exTemplateRepoStub{template: template, updateErr: updateErr}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validUpdateCmd(template.Id)
		err = svc.UpdateExerciseTemplate(context.Background(), cmd)

		require.Error(t, err)
		assert.Equal(t, updateErr, err)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("CurrentUserErrorAfterUpdate_ReturnsError", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{template: template}
		userErr := errors.New("unauthorized")
		current := &exTemplateCurrentUserStub{
			user:   newTestUser(), // valid user for GetTemplate lookup is not needed; update succeeds first
			getErr: userErr,       // but Get fails after UpdateTemplate succeeds
		}
		// Override: for Update, Get is not called (only GetTemplate on repo).
		// The service calls current.Get AFTER UpdateTemplate succeeds.
		// So current.getErr will be returned on the second call.
		// We need current.Get to fail - set user to nil so Get returns error.
		current.user = nil
		current.getErr = userErr
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		cmd := validUpdateCmd(template.Id)
		err = svc.UpdateExerciseTemplate(context.Background(), cmd)

		require.Error(t, err)
		assert.Equal(t, userErr, err)
		assert.False(t, notif.silentSyncCalled)
	})
}

// --- DeleteExerciseTemplate Tests ---

func TestExerciseTemplateService_DeleteExerciseTemplate(t *testing.T) {
	t.Run("Success_TriggersSilentSync", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{template: template}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		err = svc.DeleteExerciseTemplate(context.Background(), template.Id)

		require.NoError(t, err)
		assert.Equal(t, template.Id, repo.deletedID)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, uuid.UUIDs{user.Id}, notif.silentSyncIDs)
		assert.Equal(t, SyncEmailTemplates, notif.silentSyncTarget)
	})

	t.Run("TemplateNotFound_ReturnsError", func(t *testing.T) {
		notFoundErr := errors.New("template not found")
		repo := &exTemplateRepoStub{getErr: notFoundErr}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		err := svc.DeleteExerciseTemplate(context.Background(), uuid.New())

		require.Error(t, err)
		assert.Equal(t, notFoundErr, err)
		assert.Equal(t, uuid.Nil, repo.deletedID)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("RepoDeleteError_ReturnsError", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		deleteErr := errors.New("database delete error")
		repo := &exTemplateRepoStub{template: template, deleteErr: deleteErr}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		err = svc.DeleteExerciseTemplate(context.Background(), template.Id)

		require.Error(t, err)
		assert.Equal(t, deleteErr, err)
		assert.False(t, notif.silentSyncCalled)
	})

	t.Run("CurrentUserErrorAfterDelete_ReturnsError", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{template: template}
		userErr := errors.New("unauthorized")
		current := &exTemplateCurrentUserStub{user: nil, getErr: userErr}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		err = svc.DeleteExerciseTemplate(context.Background(), template.Id)

		require.Error(t, err)
		assert.Equal(t, userErr, err)
		assert.False(t, notif.silentSyncCalled)
	})
}

// --- GetPaginated Tests ---

func TestExerciseTemplateService_GetPaginated(t *testing.T) {
	t.Run("Success_ReturnsPaginatedResponse", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Bench Press", "Benk pres",
			"A compound chest exercise", "Slozena vjezba za prsa",
			"https://example.com/bench-press",
			"weight_and_reps",
			[]string{"chest"}, []string{"triceps"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{
			templates:  []entities.ExerciseTemplate{*template},
			totalItems: 1,
		}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		response, err := svc.GetPaginated(context.Background(), 1, 10, "", "", "", nil)

		require.NoError(t, err)
		assert.Equal(t, 1, response.Page)
		assert.Equal(t, 10, response.PageSize)
		assert.Equal(t, int64(1), response.TotalItems)
		assert.Equal(t, 1, response.TotalPages)
		require.Len(t, response.Items, 1)
	})

	t.Run("SuccessWithSearchAndFilters", func(t *testing.T) {
		template, err := entities.NewExerciseTemplate(
			"Squat", "Cucanj",
			"A compound leg exercise", "Slozena vjezba za noge",
			"https://example.com/squat",
			"weight_and_reps",
			[]string{"quadriceps"}, []string{"glutes"},
			[]string{"barbell"},
			uuid.New(),
		)
		require.NoError(t, err)

		repo := &exTemplateRepoStub{
			templates:  []entities.ExerciseTemplate{*template},
			totalItems: 1,
		}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		mine := true
		response, err := svc.GetPaginated(context.Background(), 2, 5, "squat", "quadriceps", "barbell", &mine)

		require.NoError(t, err)
		assert.Equal(t, 2, response.Page)
		assert.Equal(t, 5, response.PageSize)
		assert.Equal(t, int64(1), response.TotalItems)
		assert.Equal(t, 1, response.TotalPages)
		require.Len(t, response.Items, 1)
	})

	t.Run("EmptyResults_ReturnsEmptyResponse", func(t *testing.T) {
		repo := &exTemplateRepoStub{
			templates:  []entities.ExerciseTemplate{},
			totalItems: 0,
		}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		response, err := svc.GetPaginated(context.Background(), 1, 10, "nonexistent", "", "", nil)

		require.NoError(t, err)
		assert.Equal(t, dtos.PaginatedResponse[dtos.ExerciseTemplateDto]{
			Items:      []dtos.ExerciseTemplateDto{},
			Page:       1,
			PageSize:   10,
			TotalItems: 0,
			TotalPages: 0,
		}, response)
	})

	t.Run("CurrentUserError_ReturnsError", func(t *testing.T) {
		repo := &exTemplateRepoStub{}
		userErr := errors.New("unauthorized")
		current := &exTemplateCurrentUserStub{user: nil, getErr: userErr}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		response, err := svc.GetPaginated(context.Background(), 1, 10, "", "", "", nil)

		require.Error(t, err)
		assert.Equal(t, userErr, err)
		assert.Equal(t, dtos.PaginatedResponse[dtos.ExerciseTemplateDto]{}, response)
	})

	t.Run("RepoError_ReturnsError", func(t *testing.T) {
		dbErr := errors.New("database error")
		repo := &exTemplateRepoStub{paginatedErr: dbErr}
		user := newTestUser()
		current := &exTemplateCurrentUserStub{user: user}
		notif := &exTemplateNotifStub{}
		svc := newService(repo, current, notif)

		response, err := svc.GetPaginated(context.Background(), 1, 10, "", "", "", nil)

		require.Error(t, err)
		assert.Equal(t, dbErr, err)
		assert.Equal(t, dtos.PaginatedResponse[dtos.ExerciseTemplateDto]{}, response)
	})
}

func (n *exTemplateNotifStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *exTemplateNotifStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
