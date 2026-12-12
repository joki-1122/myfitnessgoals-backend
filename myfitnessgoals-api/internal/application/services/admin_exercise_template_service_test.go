package services

import (
	"context"
	"errors"
	"mime/multipart"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"
)

// --- Stubs ---

type adminExerciseTemplateRepoStub struct {
	template        *entities.ExerciseTemplate
	getErr          error
	createErr       error
	updateErr       error
	deleteErr       error
	updateImageErr  error
	paginatedResult []entities.ExerciseTemplate
	paginatedTotal  int64
	paginatedErr    error

	createdTemplate          *entities.ExerciseTemplate
	updatedTemplate          *entities.ExerciseTemplate
	deletedID                uuid.UUID
	updatedImageID           uuid.UUID
	updatedImageURL          string
	lastGetID                uuid.UUID
	lastPaginatedPage        int
	lastPaginatedSize        int
	lastPaginatedSearch      string
	lastPaginatedMuscleGroup string
	lastPaginatedEquipment   string
}

func (r *adminExerciseTemplateRepoStub) CreateTemplate(_ context.Context, template *entities.ExerciseTemplate) error {
	r.createdTemplate = template
	return r.createErr
}

func (r *adminExerciseTemplateRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, error) {
	return nil, nil
}

func (r *adminExerciseTemplateRepoStub) GetTemplate(_ context.Context, id uuid.UUID) (*entities.ExerciseTemplate, error) {
	r.lastGetID = id
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.template, nil
}

func (r *adminExerciseTemplateRepoStub) UpdateTemplate(_ context.Context, template *entities.ExerciseTemplate) error {
	r.updatedTemplate = template
	return r.updateErr
}

func (r *adminExerciseTemplateRepoStub) UpdateTemplateImage(_ context.Context, id uuid.UUID, imageUrl string) error {
	r.updatedImageID = id
	r.updatedImageURL = imageUrl
	return r.updateImageErr
}

func (r *adminExerciseTemplateRepoStub) DeleteTemplate(_ context.Context, id uuid.UUID) error {
	r.deletedID = id
	return r.deleteErr
}

func (r *adminExerciseTemplateRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (r *adminExerciseTemplateRepoStub) GetPaginatedAdmin(_ context.Context, page, pageSize int, search, muscleGroup, equipment string) ([]entities.ExerciseTemplate, int64, error) {
	r.lastPaginatedPage = page
	r.lastPaginatedSize = pageSize
	r.lastPaginatedSearch = search
	r.lastPaginatedMuscleGroup = muscleGroup
	r.lastPaginatedEquipment = equipment
	if r.paginatedErr != nil {
		return nil, 0, r.paginatedErr
	}
	return r.paginatedResult, r.paginatedTotal, nil
}

func (r *adminExerciseTemplateRepoStub) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (r *adminExerciseTemplateRepoStub) FindByIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
}

type adminUploadSvcStub struct {
	uploadErr      error
	deleteErr      error
	uploadedFile   *multipart.FileHeader
	uploadedFolder string
	deletedURL     string
}

func (u *adminUploadSvcStub) UploadFile(_ context.Context, file *multipart.FileHeader, folder string) (string, error) {
	u.uploadedFile = file
	u.uploadedFolder = folder
	if u.uploadErr != nil {
		return "", u.uploadErr
	}
	return "https://example.com/exercise-templates/uploaded-image.png", nil
}

func (u *adminUploadSvcStub) UploadBytes(_ context.Context, _ []byte, _, _, _ string) (string, error) {
	return "", nil
}

func (u *adminUploadSvcStub) DeleteFileByURL(_ context.Context, fileURL string) error {
	u.deletedURL = fileURL
	return u.deleteErr
}

// --- Helpers ---

func createValidSystemTemplate() *entities.ExerciseTemplate {
	primaryMG, _ := valueobjects.NewMuscleGroup("chest")
	secondaryMG, _ := valueobjects.NewMuscleGroup("triceps")
	eq1, _ := valueobjects.NewEquipment("barbell")
	eq2, _ := valueobjects.NewEquipment("bench")

	return &entities.ExerciseTemplate{
		Id:                    uuid.New(),
		NameEn:                "Bench Press",
		NameHr:                "Potis za benk",
		DescriptionEn:         "Classic chest exercise",
		DescriptionHr:         "Klasicno vjezba za prsa",
		ImageUrl:              nil,
		Link:                  "https://example.com/bench-press",
		Modality:              valueobjects.ModalityWeightAndReps,
		PrimaryMuscleGroups:   []valueobjects.MuscleGroup{primaryMG},
		SecondaryMuscleGroups: []valueobjects.MuscleGroup{secondaryMG},
		Equipments:            []valueobjects.Equipment{eq1, eq2},
		CreatedBy:             nil, // system template
	}
}

func createUserTemplate() *entities.ExerciseTemplate {
	template := createValidSystemTemplate()
	userID := uuid.New()
	template.CreatedBy = &userID
	return template
}

func validCreateCommand() *commands.CreateExerciseTemplateCommand {
	return &commands.CreateExerciseTemplateCommand{
		NameEn:                "Bench Press",
		NameHr:                "Potisak za benk",
		DescriptionEn:         "Classic chest exercise",
		DescriptionHr:         "Klasicna vjezba za prsa",
		Link:                  "https://example.com/bench-press",
		Modality:              "weight_and_reps",
		PrimaryMuscleGroups:   []string{"chest"},
		SecondaryMuscleGroups: []string{"triceps"},
		Equipments:            []string{"barbell", "bench"},
	}
}

func validUpdateCommand(id uuid.UUID) *commands.UpdateExerciseTemplateCommand {
	return &commands.UpdateExerciseTemplateCommand{
		Id:                    id,
		NameEn:                "Updated Bench Press",
		NameHr:                "Azurirani potisak",
		DescriptionEn:         "Updated chest exercise",
		DescriptionHr:         "Azurirana vjezba za prsa",
		Link:                  "https://example.com/updated-bench-press",
		Modality:              "weight_and_reps",
		PrimaryMuscleGroups:   []string{"chest"},
		SecondaryMuscleGroups: []string{"triceps", "shoulders"},
		Equipments:            []string{"barbell", "bench"},
	}
}

// --- Tests ---

func TestAdminExerciseTemplateService_CreateSystemTemplate_Success(t *testing.T) {
	ctx := context.Background()
	repo := &adminExerciseTemplateRepoStub{}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := validCreateCommand()

	id, err := svc.CreateSystemTemplate(ctx, cmd)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)
	assert.NotNil(t, repo.createdTemplate)
	assert.Equal(t, cmd.NameEn, repo.createdTemplate.NameEn)
	assert.Nil(t, repo.createdTemplate.CreatedBy) // system template has no creator
}

func TestAdminExerciseTemplateService_CreateSystemTemplate_InvalidEntity(t *testing.T) {
	ctx := context.Background()
	repo := &adminExerciseTemplateRepoStub{}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := &commands.CreateExerciseTemplateCommand{
		NameEn:              "", // empty name triggers validation error
		DescriptionEn:       "Some description",
		Link:                "https://example.com/exercise",
		Modality:            "weight_and_reps",
		PrimaryMuscleGroups: []string{"chest"},
		Equipments:          []string{"barbell"},
	}

	id, err := svc.CreateSystemTemplate(ctx, cmd)

	require.Error(t, err)
	assert.Equal(t, uuid.Nil, id)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr), "expected error to be an AppError")
}

func TestAdminExerciseTemplateService_CreateSystemTemplate_RepoCreateError(t *testing.T) {
	ctx := context.Background()
	repoErr := errors.New("database connection lost")
	repo := &adminExerciseTemplateRepoStub{createErr: repoErr}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := validCreateCommand()

	id, err := svc.CreateSystemTemplate(ctx, cmd)

	require.Error(t, err)
	assert.Equal(t, uuid.Nil, id)
	assert.Equal(t, repoErr, err)
}

func TestAdminExerciseTemplateService_UpdateSystemTemplate_Success(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repo := &adminExerciseTemplateRepoStub{template: template}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := validUpdateCommand(template.Id)

	err := svc.UpdateSystemTemplate(ctx, cmd)

	require.NoError(t, err)
	assert.Equal(t, template.Id, repo.lastGetID)
	assert.NotNil(t, repo.updatedTemplate)
	assert.Equal(t, cmd.NameEn, repo.updatedTemplate.NameEn)
	assert.Equal(t, cmd.NameHr, repo.updatedTemplate.NameHr)
}

func TestAdminExerciseTemplateService_UpdateSystemTemplate_TemplateNotFound(t *testing.T) {
	ctx := context.Background()
	repoErr := errors.New("template not found")
	repo := &adminExerciseTemplateRepoStub{getErr: repoErr}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := validUpdateCommand(uuid.New())

	err := svc.UpdateSystemTemplate(ctx, cmd)

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
}

func TestAdminExerciseTemplateService_UpdateSystemTemplate_InvalidUpdate(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repo := &adminExerciseTemplateRepoStub{template: template}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := &commands.UpdateExerciseTemplateCommand{
		Id:                  template.Id,
		NameEn:              "", // empty name triggers validation error
		DescriptionEn:       "Some description",
		Link:                "https://example.com/exercise",
		Modality:            "weight_and_reps",
		PrimaryMuscleGroups: []string{"chest"},
		Equipments:          []string{"barbell"},
	}

	err := svc.UpdateSystemTemplate(ctx, cmd)

	require.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr), "expected error to be an AppError")
	assert.Nil(t, repo.updatedTemplate)
}

func TestAdminExerciseTemplateService_UpdateSystemTemplate_RepoUpdateError(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repoErr := errors.New("database update failed")
	repo := &adminExerciseTemplateRepoStub{
		template:  template,
		updateErr: repoErr,
	}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	cmd := validUpdateCommand(template.Id)

	err := svc.UpdateSystemTemplate(ctx, cmd)

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
}

func TestAdminExerciseTemplateService_DeleteSystemTemplate_Success(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate() // CreatedBy is nil
	repo := &adminExerciseTemplateRepoStub{template: template}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	err := svc.DeleteSystemTemplate(ctx, template.Id)

	require.NoError(t, err)
	assert.Equal(t, template.Id, repo.deletedID)
	assert.Equal(t, template.Id, repo.lastGetID)
}

func TestAdminExerciseTemplateService_DeleteSystemTemplate_UserTemplate(t *testing.T) {
	ctx := context.Background()
	template := createUserTemplate() // CreatedBy is set
	repo := &adminExerciseTemplateRepoStub{template: template}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	err := svc.DeleteSystemTemplate(ctx, template.Id)

	require.Error(t, err)

	var appErr *apperrors.AppError
	assert.True(t, errors.As(err, &appErr), "expected error to be an AppError")
	assert.Equal(t, apperrors.NotFoundError, appErr.Type)
	assert.Equal(t, uuid.Nil, repo.deletedID) // delete should not be called
}

func TestAdminExerciseTemplateService_DeleteSystemTemplate_TemplateNotFound(t *testing.T) {
	ctx := context.Background()
	repoErr := errors.New("template not found")
	repo := &adminExerciseTemplateRepoStub{getErr: repoErr}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	err := svc.DeleteSystemTemplate(ctx, uuid.New())

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Equal(t, uuid.Nil, repo.deletedID)
}

func TestAdminExerciseTemplateService_DeleteSystemTemplate_RepoDeleteError(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repoErr := errors.New("database delete failed")
	repo := &adminExerciseTemplateRepoStub{
		template:  template,
		deleteErr: repoErr,
	}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	err := svc.DeleteSystemTemplate(ctx, template.Id)

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Equal(t, template.Id, repo.deletedID)
}

func TestAdminExerciseTemplateService_GetPaginatedSystemTemplates_Success(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repo := &adminExerciseTemplateRepoStub{
		paginatedResult: []entities.ExerciseTemplate{*template},
		paginatedTotal:  1,
	}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	response, err := svc.GetPaginatedSystemTemplates(ctx, 1, 10, "", "", "")

	require.NoError(t, err)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.PageSize)
	assert.Equal(t, int64(1), response.TotalItems)
	assert.Equal(t, 1, response.TotalPages)
	require.Len(t, response.Items, 1)
	assert.Equal(t, template.Id, response.Items[0].ID)
	assert.Equal(t, template.NameEn, response.Items[0].NameEn)
}

func TestAdminExerciseTemplateService_GetPaginatedSystemTemplates_WithSearch(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repo := &adminExerciseTemplateRepoStub{
		paginatedResult: []entities.ExerciseTemplate{*template},
		paginatedTotal:  1,
	}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	response, err := svc.GetPaginatedSystemTemplates(ctx, 1, 10, "bench", "", "")

	require.NoError(t, err)
	assert.Equal(t, "bench", repo.lastPaginatedSearch)
	assert.Equal(t, 1, repo.lastPaginatedPage)
	assert.Equal(t, 10, repo.lastPaginatedSize)
	assert.Len(t, response.Items, 1)
	assert.Equal(t, int64(1), response.TotalItems)
}

func TestAdminExerciseTemplateService_GetPaginatedSystemTemplates_WithMuscleAndEquipment(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repo := &adminExerciseTemplateRepoStub{
		paginatedResult: []entities.ExerciseTemplate{*template},
		paginatedTotal:  1,
	}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	response, err := svc.GetPaginatedSystemTemplates(ctx, 1, 10, "", "chest", "barbell")

	require.NoError(t, err)
	assert.Equal(t, "chest", repo.lastPaginatedMuscleGroup)
	assert.Equal(t, "barbell", repo.lastPaginatedEquipment)
	assert.Equal(t, "", repo.lastPaginatedSearch)
	assert.Len(t, response.Items, 1)
}

func TestAdminExerciseTemplateService_GetPaginatedSystemTemplates_EmptyResults(t *testing.T) {
	ctx := context.Background()
	repo := &adminExerciseTemplateRepoStub{
		paginatedResult: []entities.ExerciseTemplate{},
		paginatedTotal:  0,
	}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	response, err := svc.GetPaginatedSystemTemplates(ctx, 2, 20, "nonexistent", "", "")

	require.NoError(t, err)
	assert.Equal(t, 2, response.Page)
	assert.Equal(t, 20, response.PageSize)
	assert.Equal(t, int64(0), response.TotalItems)
	assert.Equal(t, 0, response.TotalPages)
	assert.Empty(t, response.Items)
}

func TestAdminExerciseTemplateService_GetPaginatedSystemTemplates_RepoError(t *testing.T) {
	ctx := context.Background()
	repoErr := errors.New("database query failed")
	repo := &adminExerciseTemplateRepoStub{paginatedErr: repoErr}
	svc := NewAdminExerciseTemplate(repo, &adminUploadSvcStub{}, &testLogger{})

	response, err := svc.GetPaginatedSystemTemplates(ctx, 1, 10, "", "", "")

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Equal(t, dtos.PaginatedResponse[dtos.AdminExerciseTemplateDto]{}, response)
}

func TestAdminExerciseTemplateService_UploadTemplateImage_SuccessNoOldImage(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate() // ImageUrl is nil
	repo := &adminExerciseTemplateRepoStub{template: template}
	uploadSvc := &adminUploadSvcStub{}
	svc := NewAdminExerciseTemplate(repo, uploadSvc, &testLogger{})

	file := &multipart.FileHeader{Filename: "image.png"}

	imageUrl, err := svc.UploadTemplateImage(ctx, template.Id, file)

	require.NoError(t, err)
	assert.Equal(t, "https://example.com/exercise-templates/uploaded-image.png", imageUrl)
	assert.Equal(t, template.Id, repo.updatedImageID)
	assert.Equal(t, imageUrl, repo.updatedImageURL)
	assert.Equal(t, "exercise-templates", uploadSvc.uploadedFolder)
	assert.Empty(t, uploadSvc.deletedURL) // no old image to delete
}

func TestAdminExerciseTemplateService_UploadTemplateImage_SuccessDeletesOldImage(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	oldURL := "https://example.com/exercise-templates/old-image.png"
	template.ImageUrl = &oldURL
	repo := &adminExerciseTemplateRepoStub{template: template}
	uploadSvc := &adminUploadSvcStub{}
	svc := NewAdminExerciseTemplate(repo, uploadSvc, &testLogger{})

	file := &multipart.FileHeader{Filename: "new-image.png"}

	imageUrl, err := svc.UploadTemplateImage(ctx, template.Id, file)

	require.NoError(t, err)
	assert.Equal(t, "https://example.com/exercise-templates/uploaded-image.png", imageUrl)
	assert.Equal(t, oldURL, uploadSvc.deletedURL) // old image was deleted
}

func TestAdminExerciseTemplateService_UploadTemplateImage_TemplateNotFound(t *testing.T) {
	ctx := context.Background()
	repoErr := errors.New("template not found")
	repo := &adminExerciseTemplateRepoStub{getErr: repoErr}
	uploadSvc := &adminUploadSvcStub{}
	svc := NewAdminExerciseTemplate(repo, uploadSvc, &testLogger{})

	file := &multipart.FileHeader{Filename: "image.png"}

	imageUrl, err := svc.UploadTemplateImage(ctx, uuid.New(), file)

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Empty(t, imageUrl)
}

func TestAdminExerciseTemplateService_UploadTemplateImage_UploadError(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repo := &adminExerciseTemplateRepoStub{template: template}
	uploadErr := errors.New("upload failed")
	uploadSvc := &adminUploadSvcStub{uploadErr: uploadErr}
	svc := NewAdminExerciseTemplate(repo, uploadSvc, &testLogger{})

	file := &multipart.FileHeader{Filename: "image.png"}

	imageUrl, err := svc.UploadTemplateImage(ctx, template.Id, file)

	require.Error(t, err)
	assert.Equal(t, uploadErr, err)
	assert.Empty(t, imageUrl)
	assert.Equal(t, uuid.Nil, repo.updatedImageID) // image URL should not be saved
}

func TestAdminExerciseTemplateService_UploadTemplateImage_UpdateImageError(t *testing.T) {
	ctx := context.Background()
	template := createValidSystemTemplate()
	repoErr := errors.New("database update failed")
	repo := &adminExerciseTemplateRepoStub{
		template:       template,
		updateImageErr: repoErr,
	}
	uploadSvc := &adminUploadSvcStub{}
	svc := NewAdminExerciseTemplate(repo, uploadSvc, &testLogger{})

	file := &multipart.FileHeader{Filename: "image.png"}

	imageUrl, err := svc.UploadTemplateImage(ctx, template.Id, file)

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Empty(t, imageUrl)
}

// Compile-time interface compliance checks
var _ objectstorage.UploadService = (*adminUploadSvcStub)(nil)
