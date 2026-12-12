package services

import (
	"context"
	stderrors "errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

// ---- fakes ----

type memoryInviteRepo struct {
	byTrainer   map[uuid.UUID]*entities.TrainerInvite
	aliases     map[string]uuid.UUID // previous code -> trainer (#371)
	changeErr   error
	changes     int
	signups     []*entities.TrainerInviteSignup
	createErrs  []error // returned by Create in order, before succeeding
	creates     int
	updates     int
	signupErr   error
	getCodeErr  error
	countResult int
}

func newMemoryInviteRepo() *memoryInviteRepo {
	return &memoryInviteRepo{byTrainer: map[uuid.UUID]*entities.TrainerInvite{}, aliases: map[string]uuid.UUID{}}
}

// copyInvite mimics a database: callers get their own copy, so changing it
// in memory doesn't change what's stored.
func copyInvite(invite *entities.TrainerInvite) *entities.TrainerInvite {
	if invite == nil {
		return nil
	}
	c := *invite
	return &c
}

func (r *memoryInviteRepo) GetByTrainerId(_ context.Context, id uuid.UUID) (*entities.TrainerInvite, error) {
	return copyInvite(r.byTrainer[id]), nil
}

func (r *memoryInviteRepo) GetByCode(_ context.Context, code string) (*entities.TrainerInvite, error) {
	if r.getCodeErr != nil {
		return nil, r.getCodeErr
	}
	for _, invite := range r.byTrainer {
		if invite.Code == code {
			return copyInvite(invite), nil
		}
	}
	if trainerId, ok := r.aliases[code]; ok {
		return copyInvite(r.byTrainer[trainerId]), nil
	}
	return nil, nil
}

func (r *memoryInviteRepo) ChangeCode(_ context.Context, invite *entities.TrainerInvite, previousCode string) error {
	r.changes++
	if r.changeErr != nil {
		return r.changeErr
	}
	delete(r.aliases, invite.Code)
	r.aliases[previousCode] = invite.TrainerId
	r.byTrainer[invite.TrainerId] = invite
	return nil
}

func (r *memoryInviteRepo) Create(_ context.Context, invite *entities.TrainerInvite) error {
	r.creates++
	if len(r.createErrs) > 0 {
		err := r.createErrs[0]
		r.createErrs = r.createErrs[1:]
		return err
	}
	r.byTrainer[invite.TrainerId] = invite
	return nil
}

func (r *memoryInviteRepo) Update(_ context.Context, invite *entities.TrainerInvite) error {
	r.updates++
	r.byTrainer[invite.TrainerId] = invite
	return nil
}

func (r *memoryInviteRepo) CreateSignup(_ context.Context, signup *entities.TrainerInviteSignup) error {
	if r.signupErr != nil {
		return r.signupErr
	}
	r.signups = append(r.signups, signup)
	return nil
}

func (r *memoryInviteRepo) CountSignups(_ context.Context, _ uuid.UUID) (int, error) {
	return r.countResult + len(r.signups), nil
}

type inviteTrainers struct {
	trainers map[uuid.UUID]*entities.Trainer
}

func (t inviteTrainers) GetByTrainerId(_ context.Context, id uuid.UUID) (*entities.Trainer, error) {
	if trainer, ok := t.trainers[id]; ok {
		return trainer, nil
	}
	return nil, apperrors.NewNotFoundError(apperrors.ErrTrainerNotFound, "trainer_not_found")
}

type inviteContracts struct {
	exists  bool
	created []*entities.TrainingContract
}

func (c *inviteContracts) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return c.exists, nil
}

func (c *inviteContracts) Create(_ context.Context, contract *entities.TrainingContract) error {
	c.created = append(c.created, contract)
	return nil
}

type inviteProfiles struct {
	profile *entities.TrainerProfile
}

func (p inviteProfiles) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.TrainerProfile, error) {
	return p.profile, nil
}

type inviteSubscriptions struct{ invalidated []uuid.UUID }

func (s *inviteSubscriptions) InvalidateSubscriptionCache(_ context.Context, id uuid.UUID) {
	s.invalidated = append(s.invalidated, id)
}

type inviteFixture struct {
	svc       *TrainerInviteService
	repo      *memoryInviteRepo
	contracts *inviteContracts
	notif     *pushRecorder
	subs      *inviteSubscriptions
	current   *currentUserStub
	trainer   *entities.Trainer
	client    *entities.Client
	profiles  *inviteProfiles
	now       time.Time
}

func newInviteFixture(t *testing.T) *inviteFixture {
	t.Helper()
	trainer := &entities.Trainer{Id: uuid.New(), FirstName: "Marta", LastName: "Kovač"}
	client := &entities.Client{Id: uuid.New(), FirstName: "Ana", LastName: "Horvat"}
	f := &inviteFixture{
		repo:      newMemoryInviteRepo(),
		contracts: &inviteContracts{},
		notif:     &pushRecorder{},
		subs:      &inviteSubscriptions{},
		trainer:   trainer,
		client:    client,
		profiles:  &inviteProfiles{},
		// Contracts can't start in the past, so the fixture lives next year.
		now: time.Date(time.Now().Year()+1, 1, 31, 9, 0, 0, 0, time.UTC),
		current: &currentUserStub{
			trainer: trainer,
			client:  client,
			user:    &shared.CurrentUser{Id: client.Id, Type: entities.ClientAccount},
		},
	}
	f.svc = NewTrainerInviteService(
		f.repo,
		inviteTrainers{trainers: map[uuid.UUID]*entities.Trainer{trainer.Id: trainer}},
		f.contracts,
		f.profiles,
		f.current,
		f.notif,
		&noopDashboardCache{},
		f.subs,
		"https://app.example.com/",
		&testLogger{},
	)
	f.svc.now = func() time.Time { return f.now }
	return f
}

// invite gives the fixture's trainer an invite with a known code.
func (f *inviteFixture) invite(months int) {
	f.repo.byTrainer[f.trainer.Id] = &entities.TrainerInvite{TrainerId: f.trainer.Id, Code: "ABCD2345", ContractMonths: months}
}

// ---- GetMine / UpdateMine ----

func TestTrainerInvite_GetMine_CreatesOnceAndReturnsLink(t *testing.T) {
	f := newInviteFixture(t)

	first, err := f.svc.GetMine(context.Background())
	require.NoError(t, err)
	second, err := f.svc.GetMine(context.Background())
	require.NoError(t, err)

	assert.Equal(t, 1, f.repo.creates, "the code is created only on first use")
	assert.Equal(t, first.Code, second.Code, "the code is stable")
	_, valid := entities.NormalizeInviteCode(first.Code)
	assert.True(t, valid)
	assert.Equal(t, "https://app.example.com/join/"+first.Code, first.Link)
	assert.Equal(t, entities.DefaultInviteContractMonths, first.ContractMonths)
	assert.Equal(t, 0, first.JoinedCount)
}

func TestTrainerInvite_GetMine_RetriesWhenCodeClashes(t *testing.T) {
	f := newInviteFixture(t)
	f.repo.createErrs = []error{stderrors.New("ERROR: duplicate key value violates unique constraint (SQLSTATE 23505)")}

	result, err := f.svc.GetMine(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 2, f.repo.creates)
	assert.NotEmpty(t, result.Code)
}

func TestTrainerInvite_GetMine_GivesUpAfterRepeatedClashes(t *testing.T) {
	f := newInviteFixture(t)
	clash := stderrors.New("duplicate key value violates unique constraint")
	f.repo.createErrs = []error{clash, clash, clash, clash, clash}

	_, err := f.svc.GetMine(context.Background())

	assertAppErrorType(t, err, apperrors.InternalError)
}

func TestTrainerInvite_GetMine_OtherCreateErrorIsReturned(t *testing.T) {
	f := newInviteFixture(t)
	f.repo.createErrs = []error{stderrors.New("connection refused")}

	_, err := f.svc.GetMine(context.Background())

	require.Error(t, err)
	assert.Equal(t, 1, f.repo.creates)
}

func TestTrainerInvite_GetMine_NotATrainer(t *testing.T) {
	f := newInviteFixture(t)
	f.current.getTrainerErr = apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "not_a_trainer")

	_, err := f.svc.GetMine(context.Background())

	assertAppErrorType(t, err, apperrors.ForbiddenError)
}

func TestTrainerInvite_UpdateMine_ChangesContractLength(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	result, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{ContractMonths: intPtr(3)})

	require.NoError(t, err)
	assert.Equal(t, 3, result.ContractMonths)
	assert.Equal(t, 1, f.repo.updates)
}

func TestTrainerInvite_UpdateMine_RejectsInvalidLength(t *testing.T) {
	for _, months := range []int{13, -1} {
		f := newInviteFixture(t)
		f.invite(1)

		_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{ContractMonths: intPtr(months)})

		assertAppErrorType(t, err, apperrors.ValidationError)
		assert.Equal(t, 0, f.repo.updates)
	}
}

// ---- Personal codes (#371) ----

func strPtr(v string) *string { return &v }

// otherTrainerInvite gives another trainer an invite with the given code.
func (f *inviteFixture) otherTrainerInvite(code string) uuid.UUID {
	id := uuid.New()
	f.repo.byTrainer[id] = &entities.TrainerInvite{TrainerId: id, Code: code, ContractMonths: 1}
	return id
}

func TestTrainerInvite_UpdateMine_SetsPersonalCodeAndKeepsOldOne(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	result, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("marko-12")})

	require.NoError(t, err)
	assert.Equal(t, "MARKO12", result.Code)
	assert.Equal(t, "https://app.example.com/join/MARKO12", result.Link)
	assert.Equal(t, f.trainer.Id, f.repo.aliases["ABCD2345"], "the old code keeps working")
	assert.Equal(t, 0, f.repo.updates, "contract length untouched")

	// The old code still finds the trainer, and shows the new code.
	lookup, err := f.svc.Lookup(context.Background(), "ABCD2345")
	require.NoError(t, err)
	assert.Equal(t, "MARKO12", lookup.Code)
}

func TestTrainerInvite_UpdateMine_CodeAndLengthTogether(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	result, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO"), ContractMonths: intPtr(6)})

	require.NoError(t, err)
	assert.Equal(t, "MARKO", result.Code)
	assert.Equal(t, 6, result.ContractMonths)
	assert.Equal(t, 1, f.repo.changes)
	assert.Equal(t, 1, f.repo.updates)
}

func TestTrainerInvite_UpdateMine_SameCodeIsNoOp(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	result, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("abcd 2345")})

	require.NoError(t, err)
	assert.Equal(t, "ABCD2345", result.Code)
	assert.Equal(t, 0, f.repo.changes)
}

func TestTrainerInvite_UpdateMine_TakenCodeSuggestsFreeOne(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.otherTrainerInvite("MARKO")
	f.otherTrainerInvite("MARKO2")

	_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("marko")})

	assertAppErrorType(t, err, apperrors.ConflictError)
	var appErr *apperrors.AppError
	require.True(t, stderrors.As(err, &appErr))
	assert.Equal(t, "MARKO3", appErr.Fields["suggestion"])
	assert.Equal(t, "ABCD2345", f.repo.byTrainer[f.trainer.Id].Code, "nothing saved")
	assert.Equal(t, 0, f.repo.changes)
}

func TestTrainerInvite_UpdateMine_AnotherTrainersOldCodeIsTaken(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	other := f.otherTrainerInvite("ZORAN")
	f.repo.aliases["MARKO"] = other

	_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO")})

	assertAppErrorType(t, err, apperrors.ConflictError)
}

func TestTrainerInvite_UpdateMine_CanGoBackToOwnOldCode(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO")})
	require.NoError(t, err)

	result, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("ABCD2345")})

	require.NoError(t, err)
	assert.Equal(t, "ABCD2345", result.Code)
	assert.Equal(t, f.trainer.Id, f.repo.aliases["MARKO"])
	_, stillAlias := f.repo.aliases["ABCD2345"]
	assert.False(t, stillAlias)
}

func TestTrainerInvite_UpdateMine_RaceOnSaveIsConflict(t *testing.T) {
	for _, raceErr := range []error{
		repositories.ErrInviteCodeTaken,
		stderrors.New("duplicate key value violates unique constraint"),
	} {
		f := newInviteFixture(t)
		f.invite(1)
		f.repo.changeErr = fmt.Errorf("failed to change trainer invite code: %w", raceErr)

		_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO")})

		assertAppErrorType(t, err, apperrors.ConflictError)
	}
}

func TestTrainerInvite_UpdateMine_SaveErrorIsReturned(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.repo.changeErr = stderrors.New("connection refused")

	_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO")})

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.False(t, stderrors.As(err, &appErr), "plain error, not a conflict")
}

func TestTrainerInvite_UpdateMine_InvalidOrReservedCode(t *testing.T) {
	for _, code := range []string{"AB", "MARKO_12", "ADMIN", "support1"} {
		f := newInviteFixture(t)
		f.invite(1)

		_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr(code)})

		assertAppErrorType(t, err, apperrors.ValidationError)
		assert.Equal(t, 0, f.repo.changes, code)
	}
}

func TestTrainerInvite_UpdateMine_InvalidLengthSavesNoCode(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO"), ContractMonths: intPtr(13)})

	assertAppErrorType(t, err, apperrors.ValidationError)
	assert.Equal(t, 0, f.repo.changes)
}

func TestTrainerInvite_JoinWithPersonalCode(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	_, err := f.svc.UpdateMine(context.Background(), dtos.UpdateTrainerInviteDto{Code: strPtr("MARKO")})
	require.NoError(t, err)

	result, err := f.svc.Join(context.Background(), "marko")

	require.NoError(t, err)
	assert.Equal(t, f.trainer.Id, result.TrainerId)
}

// ---- Lookup ----

func TestTrainerInvite_Lookup_ShowsTrainerAndPublishedPortfolio(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(3)
	f.profiles.profile = &entities.TrainerProfile{Slug: "marta-kovac", IsPublished: true}

	result, err := f.svc.Lookup(context.Background(), " abcd-2345 ")

	require.NoError(t, err)
	assert.Equal(t, "ABCD2345", result.Code)
	assert.Equal(t, f.trainer.Id, result.TrainerId)
	assert.Equal(t, "Marta", result.FirstName)
	assert.Equal(t, 3, result.ContractMonths)
	require.NotNil(t, result.PortfolioSlug)
	assert.Equal(t, "marta-kovac", *result.PortfolioSlug)
}

func TestTrainerInvite_Lookup_HidesUnpublishedPortfolio(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.profiles.profile = &entities.TrainerProfile{Slug: "draft", IsPublished: false}

	result, err := f.svc.Lookup(context.Background(), "ABCD2345")

	require.NoError(t, err)
	assert.Nil(t, result.PortfolioSlug)
}

func TestTrainerInvite_Lookup_UnknownOrInvalidCodeIsNotFound(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	for _, code := range []string{"ZZZZ2345", "short", "", "ABCD234O"} {
		_, err := f.svc.Lookup(context.Background(), code)
		assertAppErrorType(t, err, apperrors.NotFoundError)
	}
}

func TestTrainerInvite_Lookup_DeletedTrainerIsNotFound(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	deleted := f.now
	f.trainer.DeletedAt = &deleted

	_, err := f.svc.Lookup(context.Background(), "ABCD2345")

	assertAppErrorType(t, err, apperrors.NotFoundError)
}

func TestTrainerInvite_Lookup_TrainerMissingIsNotFound(t *testing.T) {
	f := newInviteFixture(t)
	f.repo.byTrainer[uuid.New()] = &entities.TrainerInvite{TrainerId: uuid.New(), Code: "QRST6789"}

	_, err := f.svc.Lookup(context.Background(), "QRST6789")

	assertAppErrorType(t, err, apperrors.NotFoundError)
}

func TestTrainerInvite_Lookup_RepositoryErrorIsReturned(t *testing.T) {
	f := newInviteFixture(t)
	f.repo.getCodeErr = stderrors.New("db down")

	_, err := f.svc.Lookup(context.Background(), "ABCD2345")

	require.EqualError(t, err, "db down")
}

// ---- Join (logged-in client) ----

func TestTrainerInvite_Join_CreatesPendingContractForClientToAccept(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	result, err := f.svc.Join(context.Background(), "abcd2345")

	require.NoError(t, err)
	require.Len(t, f.contracts.created, 1)
	contract := f.contracts.created[0]
	assert.Equal(t, result.ContractId, contract.Id)
	assert.Equal(t, f.trainer.Id, result.TrainerId)
	assert.Equal(t, f.client.Id, contract.ClientId)
	assert.Equal(t, entities.InitiatedByTrainer, contract.InitiatedBy, "the client is the one who accepts")
	assert.Equal(t, "pending", string(contract.ContractStatus))

	require.Len(t, f.repo.signups, 1)
	assert.Equal(t, entities.InviteSourceLink, f.repo.signups[0].Source)
	assert.Equal(t, "ABCD2345", f.repo.signups[0].Code)
	assert.Equal(t, []uuid.UUID{f.trainer.Id}, f.subs.invalidated)

	require.Len(t, f.notif.pushes, 1)
	push := f.notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{f.trainer.Id}, push.AccountIds)
	assert.Equal(t, localization.KeyInviteClientJoinedTitle, push.TitleKey)
	assert.Equal(t, []interface{}{"Ana Horvat"}, push.BodyArgs)
	assert.Equal(t, ActionOpenTrainingContract, push.Action)
	require.Len(t, f.notif.silent, 1)
	assert.Equal(t, uuid.UUIDs{f.client.Id}, f.notif.silent[0].accountIds)
}

func TestTrainerInvite_Join_OnlyClients(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.current.user = &shared.CurrentUser{Id: f.trainer.Id, Type: entities.TrainerAccount}

	_, err := f.svc.Join(context.Background(), "ABCD2345")

	assertAppErrorType(t, err, apperrors.ForbiddenError)
	assert.Empty(t, f.contracts.created)
}

func TestTrainerInvite_Join_ExistingContractIsConflict(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.contracts.exists = true

	_, err := f.svc.Join(context.Background(), "ABCD2345")

	assertAppErrorType(t, err, apperrors.ConflictError)
	assert.Empty(t, f.contracts.created)
	assert.Empty(t, f.notif.pushes)
}

func TestTrainerInvite_Join_UnknownCodeIsNotFound(t *testing.T) {
	f := newInviteFixture(t)

	_, err := f.svc.Join(context.Background(), "ABCD2345")

	assertAppErrorType(t, err, apperrors.NotFoundError)
}

func TestTrainerInvite_Join_SignupFailureDoesNotUndoConnection(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.repo.signupErr = stderrors.New("insert failed")

	_, err := f.svc.Join(context.Background(), "ABCD2345")

	require.NoError(t, err)
	assert.Len(t, f.contracts.created, 1)
}

// ---- ConnectNewClient (registration) ----

func TestTrainerInvite_ConnectNewClient_ValidCode(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(3)

	f.svc.ConnectNewClient(context.Background(), "ABCD2345", f.client)

	require.Len(t, f.contracts.created, 1)
	contract := f.contracts.created[0]
	year := f.now.Year()
	assert.Equal(t, time.Date(year, 1, 31, 0, 0, 0, 0, time.UTC), time.Time(contract.StartDate).UTC())
	assert.Equal(t, time.Date(year, 4, 30, 0, 0, 0, 0, time.UTC), time.Time(*contract.EndDate).UTC(), "3 months, clamped to the month's last day")
	require.Len(t, f.repo.signups, 1)
	assert.Equal(t, entities.InviteSourceRegistration, f.repo.signups[0].Source)
}

func TestTrainerInvite_ConnectNewClient_OngoingInvite(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(entities.OngoingInviteContractMonths)

	f.svc.ConnectNewClient(context.Background(), "ABCD2345", f.client)

	require.Len(t, f.contracts.created, 1)
	assert.True(t, f.contracts.created[0].IsOngoing())
}

func TestTrainerInvite_ConnectNewClient_BadInputIsIgnored(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)

	f.svc.ConnectNewClient(context.Background(), "", f.client)
	f.svc.ConnectNewClient(context.Background(), "NOPE", f.client)
	f.svc.ConnectNewClient(context.Background(), "ZZZZ2345", f.client)
	f.svc.ConnectNewClient(context.Background(), "ABCD2345", nil)

	assert.Empty(t, f.contracts.created)
}

func TestTrainerInvite_ConnectNewClient_ErrorsAreSwallowed(t *testing.T) {
	f := newInviteFixture(t)
	f.invite(1)
	f.contracts.exists = true
	f.svc.ConnectNewClient(context.Background(), "ABCD2345", f.client)
	assert.Empty(t, f.contracts.created)

	f.repo.getCodeErr = stderrors.New("db down")
	f.svc.ConnectNewClient(context.Background(), "ABCD2345", f.client)
	assert.Empty(t, f.contracts.created)
}

// ---- registration hook ----

type recordingInviteConnector struct {
	code   string
	client *entities.Client
}

func (r *recordingInviteConnector) ConnectNewClient(_ context.Context, code string, client *entities.Client) {
	r.code = code
	r.client = client
}

func TestClientService_RegisterClient_WithInviteCode_ConnectsTrainer(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{clientRepo: clientRepo}
	connector := &recordingInviteConnector{}
	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{},
		&mockClientServiceCurrentUserService{}, &mockClientServiceEmailSender{}, &testLogger{})
	svc.(*ClientService).WithInvites(connector)

	_, err := svc.RegisterClient(context.Background(), &commands.RegisterClientCommand{
		FirstName: "Ana", LastName: "Horvat", Sex: "female", DateOfBirth: "01-01-1995",
		Email: "ana@example.com", Password: "StrongPass123!", Country: "HR",
		TermsAccepted: true, PrivacyAccepted: true, HealthDataConsent: true,
		InviteCode: "ABCD2345",
	})

	require.NoError(t, err)
	assert.Equal(t, "ABCD2345", connector.code)
	require.NotNil(t, connector.client)
	assert.Equal(t, "Ana", connector.client.FirstName)
}

func TestClientService_RegisterClient_WithoutInviteCode_SkipsConnector(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	clientRepo := &mockClientServiceClientRepo{}
	accountRepo := &mockClientServiceAccountRepo{clientRepo: clientRepo}
	connector := &recordingInviteConnector{}
	svc := NewClient(clientRepo, accountRepo, &mockClientServiceAnalyticsRepo{}, &mockClientServiceNotificationSvc{},
		&mockClientServiceCurrentUserService{}, &mockClientServiceEmailSender{}, &testLogger{})
	svc.(*ClientService).WithInvites(connector)

	_, err := svc.RegisterClient(context.Background(), &commands.RegisterClientCommand{
		FirstName: "Ana", LastName: "Horvat", Sex: "female", DateOfBirth: "01-01-1995",
		Email: "ana@example.com", Password: "StrongPass123!", Country: "HR",
		TermsAccepted: true, PrivacyAccepted: true, HealthDataConsent: true,
	})

	require.NoError(t, err)
	assert.Nil(t, connector.client)
}
