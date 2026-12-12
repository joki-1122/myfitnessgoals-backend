package entities

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
	"time"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/utils"

	"github.com/google/uuid"
)

// Random invite codes (#356) are short and easy to type: no 0/O or 1/I/L.
// Trainers can replace theirs with a personal code (#371) of 4-16 letters and
// digits, e.g. MARKO12.
const (
	inviteCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	InviteCodeLength   = 8

	MinInviteCodeLength = 4
	MaxInviteCodeLength = 16

	// MaxInviteCodeAliases is how many previous codes keep working after a
	// trainer changes theirs. Older ones are released so a trainer can't hold
	// on to many names.
	MaxInviteCodeAliases = 10

	// OngoingInviteContractMonths makes invite contracts open-ended.
	OngoingInviteContractMonths = 0
	// DefaultInviteContractMonths stays 1 until the web invite settings can
	// show "ongoing"; older web builds render 0 as "0 months".
	DefaultInviteContractMonths = 1
	MinInviteContractMonths     = 0
	MaxInviteContractMonths     = 12
)

// Where a client used the invite code.
const (
	InviteSourceRegistration = "registration" // signed up with the code
	InviteSourceLink         = "link"         // already had an account and opened the link
)

// TrainerInvite is a trainer's personal invite code. A client who joins with
// it gets a pending contract with the trainer that lasts ContractMonths, or is
// ongoing when ContractMonths is 0.
type TrainerInvite struct {
	TrainerId      uuid.UUID
	Code           string
	ContractMonths int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TrainerInviteSignup records that a client joined through a trainer's invite.
type TrainerInviteSignup struct {
	Id         uuid.UUID
	TrainerId  uuid.UUID
	ClientId   uuid.UUID
	ContractId *uuid.UUID
	Code       string
	Source     string
	CreatedAt  time.Time
}

// NewTrainerInvite creates an invite with a fresh random code and the default
// contract length.
func NewTrainerInvite(trainerId uuid.UUID, now time.Time) (*TrainerInvite, error) {
	code, err := generateInviteCode()
	if err != nil {
		return nil, err
	}
	return &TrainerInvite{
		TrainerId:      trainerId,
		Code:           code,
		ContractMonths: DefaultInviteContractMonths,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// SetContractMonths changes how long contracts created from this invite last.
func (i *TrainerInvite) SetContractMonths(months int, now time.Time) error {
	if months < MinInviteContractMonths || months > MaxInviteContractMonths {
		return errors.NewValidationError(errors.ErrRequiredField, "invite_contract_months_invalid", map[string]interface{}{
			"field": "contract_months",
			"min":   MinInviteContractMonths,
			"max":   MaxInviteContractMonths,
		})
	}
	i.ContractMonths = months
	i.UpdatedAt = now
	return nil
}

// SetCode replaces the invite's code with a personal one. It returns the
// previous code so the caller can keep it working as an alias.
func (i *TrainerInvite) SetCode(raw string, now time.Time) (string, error) {
	code, ok := NormalizeInviteCode(raw)
	if !ok {
		return "", errors.NewValidationError(errors.ErrRequiredField, "invite_code_invalid", map[string]interface{}{
			"field": "code",
			"min":   MinInviteCodeLength,
			"max":   MaxInviteCodeLength,
		})
	}
	if isReservedInviteCode(code) {
		return "", errors.NewValidationError(errors.ErrRequiredField, "invite_code_reserved", map[string]interface{}{
			"field": "code",
		})
	}
	previous := i.Code
	i.Code = code
	i.UpdatedAt = now
	return previous, nil
}

// Codes that could make a client think the invite comes from us.
var (
	reservedInviteCodes = map[string]bool{
		"HELP": true, "INFO": true, "MFG": true, "MODERATOR": true, "NULL": true,
		"ROOT": true, "STAFF": true, "SYSTEM": true, "TEAM": true, "TEST": true,
		"UNDEFINED": true,
	}
	reservedInviteCodePrefixes = []string{"ADMIN", "MYFITNESSGOALS", "OFFICIAL", "SUPPORT"}
)

func isReservedInviteCode(code string) bool {
	if reservedInviteCodes[code] {
		return true
	}
	for _, prefix := range reservedInviteCodePrefixes {
		if strings.HasPrefix(code, prefix) {
			return true
		}
	}
	return false
}

// InviteCodeSuggestions returns alternatives for a taken code: the code with
// a number added (MARKO -> MARKO2 ... MARKO99), shortened to fit if needed.
func InviteCodeSuggestions(code string) []string {
	base := code
	if len(base) > MaxInviteCodeLength-2 {
		base = base[:MaxInviteCodeLength-2]
	}
	suggestions := make([]string, 0, 98)
	for n := 2; n <= 99; n++ {
		suggestions = append(suggestions, base+strconv.Itoa(n))
	}
	return suggestions
}

// ContractDates returns the start (today) and end date of a contract created
// from this invite, in the API date format. end is empty for an ongoing contract.
func (i *TrainerInvite) ContractDates(now time.Time) (start, end string) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	start = today.Format(utils.DateOnlyLayout)
	if i.ContractMonths == OngoingInviteContractMonths {
		return start, ""
	}
	return start, addMonthsClamped(today, i.ContractMonths).Format(utils.DateOnlyLayout)
}

// addMonthsClamped adds months and keeps the day inside the target month
// (31 Jan + 1 month = 28/29 Feb, not 3 Mar as time.AddDate gives).
func addMonthsClamped(day time.Time, months int) time.Time {
	firstOfTarget := time.Date(day.Year(), day.Month()+time.Month(months), 1, 0, 0, 0, 0, day.Location())
	lastDay := firstOfTarget.AddDate(0, 1, -1).Day()
	return firstOfTarget.AddDate(0, 0, min(day.Day(), lastDay)-1)
}

// NewTrainerInviteSignup records a client joining through an invite.
func NewTrainerInviteSignup(invite *TrainerInvite, clientId, contractId uuid.UUID, source string, now time.Time) *TrainerInviteSignup {
	return &TrainerInviteSignup{
		Id:         uuid.New(),
		TrainerId:  invite.TrainerId,
		ClientId:   clientId,
		ContractId: &contractId,
		Code:       invite.Code,
		Source:     source,
		CreatedAt:  now,
	}
}

// NormalizeInviteCode makes a typed code comparable: upper case, without
// spaces or dashes. It reports false when the result can't be a valid code
// (4-16 letters A-Z and digits), so lookups for obvious garbage can be skipped.
func NormalizeInviteCode(raw string) (string, bool) {
	code := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(strings.TrimSpace(raw)))
	if len(code) < MinInviteCodeLength || len(code) > MaxInviteCodeLength {
		return code, false
	}
	for _, r := range code {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return code, false
		}
	}
	return code, true
}

func generateInviteCode() (string, error) {
	var b strings.Builder
	alphabetSize := big.NewInt(int64(len(inviteCodeAlphabet)))
	for range InviteCodeLength {
		n, err := rand.Int(rand.Reader, alphabetSize)
		if err != nil {
			return "", err
		}
		b.WriteByte(inviteCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}
