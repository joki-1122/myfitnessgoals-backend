package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTrainerInvite_GeneratesValidUniqueCodes(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		invite, err := NewTrainerInvite(uuid.New(), time.Now())
		require.NoError(t, err)
		code, ok := NormalizeInviteCode(invite.Code)
		assert.True(t, ok, invite.Code)
		assert.Equal(t, invite.Code, code)
		assert.Equal(t, DefaultInviteContractMonths, invite.ContractMonths)
		seen[invite.Code] = true
	}
	assert.Greater(t, len(seen), 195, "codes should practically never repeat")
}

func TestNormalizeInviteCode(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"ABCD2345", "ABCD2345", true},
		{" abcd-2345 ", "ABCD2345", true},
		{"ab cd 23 45", "ABCD2345", true},
		{"marko12", "MARKO12", true},                      // personal code (#371)
		{"Marko-Fit 10", "MARKOFIT10", true},              // 0, I and O are fine in personal codes
		{"ABC", "ABC", false},                             // too short
		{"ABCDEFGHJKMNPQRST", "ABCDEFGHJKMNPQRST", false}, // 17, too long
		{"MARKO_12", "MARKO_12", false},                   // only letters and digits
		{"MARKOČ", "MARKOČ", false},                       // ASCII letters only
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := NormalizeInviteCode(c.in)
		assert.Equal(t, c.want, got, c.in)
		assert.Equal(t, c.ok, ok, c.in)
	}
}

func TestTrainerInvite_SetCode(t *testing.T) {
	now := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	invite := &TrainerInvite{Code: "H7X2HDK3"}

	previous, err := invite.SetCode(" marko-12 ", now)
	require.NoError(t, err)
	assert.Equal(t, "H7X2HDK3", previous)
	assert.Equal(t, "MARKO12", invite.Code)
	assert.Equal(t, now, invite.UpdatedAt)

	for _, bad := range []string{"AB", "MARKO_12", "ADMIN", "admin2", "Support", "MyFitnessGoals1", "test", "official"} {
		_, err := invite.SetCode(bad, now)
		assert.Error(t, err, bad)
	}
	assert.Equal(t, "MARKO12", invite.Code, "invalid codes leave it unchanged")

	// Names that merely contain a reserved word are fine.
	_, err = invite.SetCode("TESTA", now)
	assert.NoError(t, err)
}

func TestInviteCodeSuggestions(t *testing.T) {
	s := InviteCodeSuggestions("MARKO")
	assert.Equal(t, "MARKO2", s[0])
	assert.Equal(t, "MARKO99", s[len(s)-1])

	long := InviteCodeSuggestions("ABCDEFGHIJKLMNOP") // 16 chars
	for _, code := range long {
		_, ok := NormalizeInviteCode(code)
		assert.True(t, ok, code)
	}
	assert.Equal(t, "ABCDEFGHIJKLMN2", long[0])
}

func TestTrainerInvite_SetContractMonths(t *testing.T) {
	invite := &TrainerInvite{ContractMonths: 1}
	now := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

	require.NoError(t, invite.SetContractMonths(12, now))
	assert.Equal(t, 12, invite.ContractMonths)
	assert.Equal(t, now, invite.UpdatedAt)

	assert.Error(t, invite.SetContractMonths(-1, now))
	assert.Error(t, invite.SetContractMonths(13, now))
	assert.Equal(t, 12, invite.ContractMonths, "invalid values leave it unchanged")

	require.NoError(t, invite.SetContractMonths(OngoingInviteContractMonths, now))
	assert.Equal(t, 0, invite.ContractMonths, "0 makes invite contracts ongoing")
}

func TestTrainerInvite_ContractDates(t *testing.T) {
	cases := []struct {
		now         time.Time
		months      int
		start, end  string
		description string
	}{
		{time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC), 1, "10-03-2026", "10-04-2026", "plain month"},
		{time.Date(2026, 1, 31, 8, 0, 0, 0, time.UTC), 1, "31-01-2026", "28-02-2026", "clamped to February"},
		{time.Date(2028, 1, 31, 8, 0, 0, 0, time.UTC), 1, "31-01-2028", "29-02-2028", "leap year"},
		{time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC), 3, "15-11-2026", "15-02-2027", "across the year"},
		{time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC), 12, "01-06-2026", "01-06-2027", "a year"},
		{time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC), 0, "01-06-2026", "", "ongoing has no end date"},
	}
	for _, c := range cases {
		invite := &TrainerInvite{ContractMonths: c.months}
		start, end := invite.ContractDates(c.now)
		assert.Equal(t, c.start, start, c.description)
		assert.Equal(t, c.end, end, c.description)
	}
}

func TestNewTrainerInviteSignup(t *testing.T) {
	invite := &TrainerInvite{TrainerId: uuid.New(), Code: "ABCD2345"}
	clientId, contractId := uuid.New(), uuid.New()
	now := time.Now()

	signup := NewTrainerInviteSignup(invite, clientId, contractId, InviteSourceLink, now)

	assert.NotEqual(t, uuid.Nil, signup.Id)
	assert.Equal(t, invite.TrainerId, signup.TrainerId)
	assert.Equal(t, clientId, signup.ClientId)
	require.NotNil(t, signup.ContractId)
	assert.Equal(t, contractId, *signup.ContractId)
	assert.Equal(t, "ABCD2345", signup.Code)
	assert.Equal(t, InviteSourceLink, signup.Source)
}
