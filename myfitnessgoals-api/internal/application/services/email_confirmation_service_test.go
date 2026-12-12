package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

// ---- fakes ----

type confirmAccountStore struct {
	accounts  map[uuid.UUID]*entities.Account
	updateErr error
	updates   int
}

func (s *confirmAccountStore) GetAccountById(_ context.Context, id uuid.UUID) (*entities.Account, error) {
	if a, ok := s.accounts[id]; ok {
		return a, nil
	}
	return nil, apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "account_not_found")
}

func (s *confirmAccountStore) Update(_ context.Context, _ *entities.Account) error {
	s.updates++
	return s.updateErr
}

type confirmJobsRepo struct {
	reminderCalls []struct {
		after, before, sentBefore time.Time
		sentSoFar                 int
	}
	reminders map[int][]entities.Account
	marked    map[uuid.UUID]int
	abandoned []entities.Account
	markErr   error
	listErr   error
}

func (r *confirmJobsRepo) ListUnconfirmedForReminder(_ context.Context, after, before, sentBefore time.Time, sentSoFar, _ int) ([]entities.Account, error) {
	r.reminderCalls = append(r.reminderCalls, struct {
		after, before, sentBefore time.Time
		sentSoFar                 int
	}{after, before, sentBefore, sentSoFar})
	return r.reminders[sentSoFar], r.listErr
}

func (r *confirmJobsRepo) MarkConfirmationReminderSent(_ context.Context, account *entities.Account, reminder int, _ time.Time) error {
	if r.markErr != nil {
		return r.markErr
	}
	if r.marked == nil {
		r.marked = map[uuid.UUID]int{}
	}
	r.marked[account.Id] = reminder
	return nil
}

func (r *confirmJobsRepo) ListAbandonedUnconfirmed(_ context.Context, _, _ time.Time, _ int) ([]entities.Account, error) {
	return r.abandoned, r.listErr
}

type confirmNames struct{}

func (confirmNames) GetByTrainerId(_ context.Context, id uuid.UUID) (*entities.Trainer, error) {
	return &entities.Trainer{Id: id, FirstName: "Marta"}, nil
}
func (confirmNames) GetClientById(_ context.Context, id uuid.UUID) (*entities.Client, error) {
	return &entities.Client{Id: id, FirstName: "Ana"}, nil
}

type confirmContracts struct{ connected bool }

func (c confirmContracts) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return c.connected, nil
}

type confirmCleaner struct {
	removed []uuid.UUID
	err     error
}

func (c *confirmCleaner) CleanupAccount(_ context.Context, id uuid.UUID, _, _ string) error {
	if c.err != nil {
		return c.err
	}
	c.removed = append(c.removed, id)
	return nil
}

type confirmSender struct {
	sent  []sentConfirmation
	err   error
	reset int
}

type sentConfirmation struct {
	firstName, email, token, lang string
}

func (s *confirmSender) SendResetPassword(_ context.Context, _, _ string) error {
	s.reset++
	return nil
}

func (s *confirmSender) SendRegisterEmail(ctx context.Context, firstName, email, token string) error {
	if s.err != nil {
		return s.err
	}
	s.sent = append(s.sent, sentConfirmation{firstName, email, token, contextutils.GetLanguage(ctx)})
	return nil
}

type confirmFixture struct {
	svc      *EmailConfirmationService
	store    *confirmAccountStore
	jobs     *confirmJobsRepo
	sender   *confirmSender
	cleaner  *confirmCleaner
	notif    *pushRecorder
	account  *entities.Account
	now      time.Time
	contract *confirmContracts
}

func newConfirmFixture(t *testing.T, accountType string, confirmed bool) *confirmFixture {
	t.Helper()
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	acc, err := entities.NewAccount("ana@example.com", fakePw("Strong"), accountType, "HR", uuid.New(), true, true)
	require.NoError(t, err)
	acc.IsEmailConfirmed = confirmed
	acc.DeviceLanguage = "hr"

	f := &confirmFixture{
		store:    &confirmAccountStore{accounts: map[uuid.UUID]*entities.Account{acc.Id: acc}},
		jobs:     &confirmJobsRepo{reminders: map[int][]entities.Account{}},
		sender:   &confirmSender{},
		cleaner:  &confirmCleaner{},
		notif:    &pushRecorder{},
		account:  acc,
		now:      time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC),
		contract: &confirmContracts{},
	}
	current := &currentUserStub{user: &shared.CurrentUser{Id: acc.Id, Type: accountType}}
	f.svc = NewEmailConfirmationService(f.store, f.jobs, confirmNames{}, confirmNames{}, f.contract, f.cleaner, f.sender, f.notif, current, &testLogger{})
	f.svc.now = func() time.Time { return f.now }
	return f
}

func assertAppErr(t *testing.T, err error, typ apperrors.ErrorType, message string) {
	t.Helper()
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, typ, appErr.Type)
	if message != "" {
		assert.Equal(t, message, appErr.Message)
	}
}

// ---- Confirm ----

func TestEmailConfirmation_Confirm(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	token, err := utils.GenerateEmailConfirmationToken(f.account.Id, string(f.account.Email), f.now)
	require.NoError(t, err)

	res, err := f.svc.Confirm(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, entities.ClientAccount, res.AccountType)
	assert.False(t, res.AlreadyConfirmed)
	assert.True(t, f.account.IsEmailConfirmed)
	assert.Equal(t, 1, f.store.updates)
	require.Len(t, f.notif.silent, 1)
	assert.Equal(t, []string{SyncProfile}, f.notif.silent[0].targets)

	again, err := f.svc.Confirm(context.Background(), token)
	require.NoError(t, err)
	assert.True(t, again.AlreadyConfirmed, "following the link twice is fine")
}

func TestEmailConfirmation_Confirm_Rejections(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	ctx := context.Background()

	_, err := f.svc.Confirm(ctx, "garbage")
	assertAppErr(t, err, apperrors.ValidationError, "")

	expired, _ := utils.GenerateEmailConfirmationToken(f.account.Id, string(f.account.Email), f.now.Add(-utils.EmailConfirmationTokenLifetime-time.Hour))
	_, err = f.svc.Confirm(ctx, expired)
	assertAppErr(t, err, apperrors.ValidationError, "")

	// link for an address the user has since changed
	oldAddress, _ := utils.GenerateEmailConfirmationToken(f.account.Id, "old@example.com", f.now)
	_, err = f.svc.Confirm(ctx, oldAddress)
	assertAppErr(t, err, apperrors.ValidationError, "")

	unknown, _ := utils.GenerateEmailConfirmationToken(uuid.New(), "ana@example.com", f.now)
	_, err = f.svc.Confirm(ctx, unknown)
	assertAppErr(t, err, apperrors.ValidationError, "")

	assert.False(t, f.account.IsEmailConfirmed)
}

// ---- Resend ----

func TestEmailConfirmation_Resend(t *testing.T) {
	f := newConfirmFixture(t, entities.TrainerAccount, false)
	ctx := contextutils.SetLanguage(context.Background(), "en")

	require.NoError(t, f.svc.Resend(ctx))
	require.Len(t, f.sender.sent, 1)
	assert.Equal(t, "Marta", f.sender.sent[0].firstName)
	assert.Equal(t, "ana@example.com", f.sender.sent[0].email)
	id, email, err := utils.ParseEmailConfirmationToken(f.sender.sent[0].token)
	require.NoError(t, err)
	assert.Equal(t, f.account.Id, id)
	assert.Equal(t, "ana@example.com", email)
	require.NotNil(t, f.account.ConfirmationEmailSentAt)

	// cooldown
	err = f.svc.Resend(ctx)
	assertAppErr(t, err, apperrors.ConflictError, "")
	f.now = f.now.Add(entities.ConfirmationResendCooldown)
	require.NoError(t, f.svc.Resend(ctx))
	assert.Len(t, f.sender.sent, 2)
}

func TestEmailConfirmation_Resend_AlreadyConfirmedAndSendFailure(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, true)
	assertAppErr(t, f.svc.Resend(context.Background()), apperrors.ValidationError, "")

	f = newConfirmFixture(t, entities.ClientAccount, false)
	f.sender.err = errFake
	err := f.svc.Resend(context.Background())
	require.Error(t, err)
	assert.Nil(t, f.account.ConfirmationEmailSentAt, "not marked as sent")
}

// ---- ChangeEmail ----

func TestEmailConfirmation_ChangeEmail(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	f.account.ConfirmationRemindersSent = 1

	require.NoError(t, f.svc.ChangeEmail(context.Background(), " New@Example.com "))
	assert.Equal(t, "new@example.com", string(f.account.Email))
	assert.Equal(t, 0, f.account.ConfirmationRemindersSent, "reminders restart for the new address")
	require.Len(t, f.sender.sent, 1)
	assert.Equal(t, "new@example.com", f.sender.sent[0].email)
	require.Len(t, f.notif.silent, 1)
}

func TestEmailConfirmation_ChangeEmail_Rejections(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, true)
	assertAppErr(t, f.svc.ChangeEmail(context.Background(), "x@example.com"), apperrors.ValidationError, "")

	f = newConfirmFixture(t, entities.ClientAccount, false)
	assertAppErr(t, f.svc.ChangeEmail(context.Background(), "not-an-email"), apperrors.ValidationError, "")
	assertAppErr(t, f.svc.ChangeEmail(context.Background(), "ana@example.com"), apperrors.ValidationError, "")

	f.store.updateErr = errFake
	require.ErrorIs(t, f.svc.ChangeEmail(context.Background(), "other@example.com"), errFake)
}

func TestEmailConfirmation_ChangeEmail_SendFailureStillChanges(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	f.sender.err = errFake
	require.NoError(t, f.svc.ChangeEmail(context.Background(), "new@example.com"))
	assert.Equal(t, "new@example.com", string(f.account.Email))
	assert.Nil(t, f.account.ConfirmationEmailSentAt)
}

// ---- Status / SendFor ----

func TestEmailConfirmation_StatusAndSendFor(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)

	st, err := f.svc.Status(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ana@example.com", st.Email)
	assert.False(t, st.EmailConfirmed)

	require.NoError(t, f.svc.SendFor(context.Background(), f.account))
	require.Len(t, f.sender.sent, 1)
	assert.Equal(t, "hr", f.sender.sent[0].lang, "uses the account's own language")
	assert.Equal(t, "Ana", f.sender.sent[0].firstName)
	assert.NotNil(t, f.account.ConfirmationEmailSentAt)
}

// ---- guards ----

func TestEmailConfirmation_Guards(t *testing.T) {
	ctx := context.Background()

	f := newConfirmFixture(t, entities.TrainerAccount, false)
	assertAppErr(t, f.svc.RequireConfirmed(ctx, f.account.Id), apperrors.ForbiddenError, "")
	assertAppErr(t, f.svc.RequireConfirmedUnlessConnected(ctx, f.account.Id, uuid.New(), f.account.Id), apperrors.ForbiddenError, "")

	f.contract.connected = true
	require.NoError(t, f.svc.RequireConfirmedUnlessConnected(ctx, f.account.Id, uuid.New(), f.account.Id),
		"chatting with someone you have a contract (request) with is allowed")

	f = newConfirmFixture(t, entities.TrainerAccount, true)
	require.NoError(t, f.svc.RequireConfirmed(ctx, f.account.Id))
	require.NoError(t, f.svc.RequireConfirmedUnlessConnected(ctx, f.account.Id, uuid.New(), f.account.Id))

	_, err := f.svc.Status(context.Background())
	require.NoError(t, err)
	require.Error(t, f.svc.RequireConfirmed(ctx, uuid.New()), "unknown account")
}

// ---- jobs ----

func TestEmailConfirmation_SendReminders(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	second := *f.account
	second.Id = uuid.New()
	second.Type = entities.TrainerAccount
	f.jobs.reminders[0] = []entities.Account{*f.account}
	f.jobs.reminders[1] = []entities.Account{second}

	res, err := f.svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &EmailConfirmationJobResult{Processed: 2}, res)
	assert.Equal(t, 1, f.jobs.marked[f.account.Id])
	assert.Equal(t, 2, f.jobs.marked[second.Id])
	require.Len(t, f.sender.sent, 2)
	assert.Equal(t, "hr", f.sender.sent[0].lang)

	require.Len(t, f.jobs.reminderCalls, 2)
	day2, day7 := f.jobs.reminderCalls[0], f.jobs.reminderCalls[1]
	assert.Equal(t, f.now.Add(-2*24*time.Hour), day2.before)
	assert.Equal(t, f.now.Add(-7*24*time.Hour), day7.before)
	assert.Equal(t, f.now.Add(-30*24*time.Hour), day2.after, "only accounts from the last 30 days")
	assert.Equal(t, f.now.Add(-24*time.Hour), day2.sentBefore, "no reminder right after a resend")
}

func TestEmailConfirmation_SendReminders_Failures(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	f.jobs.reminders[0] = []entities.Account{*f.account}
	f.sender.err = errFake
	res, err := f.svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, res.Failed)
	assert.Empty(t, f.jobs.marked, "a failed reminder is retried next run")

	f.sender.err = nil
	f.jobs.markErr = errFake
	res, err = f.svc.SendReminders(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, res.Failed)

	f.jobs.listErr = errFake
	_, err = f.svc.SendReminders(context.Background())
	require.ErrorIs(t, err, errFake)
}

func TestEmailConfirmation_RemoveAbandonedUnconfirmed(t *testing.T) {
	f := newConfirmFixture(t, entities.ClientAccount, false)
	other := *f.account
	other.Id = uuid.New()
	f.jobs.abandoned = []entities.Account{*f.account, other}

	res, err := f.svc.RemoveAbandonedUnconfirmed(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &EmailConfirmationJobResult{Processed: 2}, res)
	assert.ElementsMatch(t, []uuid.UUID{f.account.Id, other.Id}, f.cleaner.removed)

	f.cleaner.err = errFake
	res, err = f.svc.RemoveAbandonedUnconfirmed(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, res.Failed)

	f.jobs.listErr = errFake
	_, err = f.svc.RemoveAbandonedUnconfirmed(context.Background())
	require.ErrorIs(t, err, errFake)
}

// ---- entity rules ----

func TestAccount_EmailConfirmationRules(t *testing.T) {
	acc, err := entities.NewAccount("ana@example.com", fakePw("Strong"), entities.TrainerAccount, "HR", uuid.New(), true, true)
	require.NoError(t, err)
	now := time.Now()

	assertAppErr(t, acc.RequireConfirmedEmail(), apperrors.ForbiddenError, "email_confirmation_required")
	assertAppErr(t, acc.CanSubscribe(), apperrors.ForbiddenError, "email_confirmation_required")
	require.NoError(t, acc.CanResendConfirmation(now))

	acc.RecordConfirmationEmailSent(now)
	assertAppErr(t, acc.CanResendConfirmation(now.Add(30*time.Second)), apperrors.ConflictError, "confirmation_recently_sent")
	require.NoError(t, acc.CanResendConfirmation(now.Add(entities.ConfirmationResendCooldown)))

	acc.IsEmailConfirmed = true
	require.NoError(t, acc.RequireConfirmedEmail())
	assertAppErr(t, acc.CanResendConfirmation(now), apperrors.ValidationError, "email_already_confirmed")
	assertAppErr(t, acc.ChangeUnconfirmedEmail("x@example.com", now), apperrors.ValidationError, "email_already_confirmed")
}
