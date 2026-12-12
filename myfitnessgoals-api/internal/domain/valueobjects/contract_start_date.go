package valueobjects

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/utils"
)

type ContractStartDate time.Time

func NewContractStartDate(startDate string) (*ContractStartDate, error) {
	date, err := utils.ParseDateOnly(startDate)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if date.Before(today) {
		return nil, errors.NewValidationError(
			errors.ErrContractDateInPast,
			"contract_start_date_in_past",
			map[string]interface{}{
				"field":         "start_date",
				"provided_date": date.Format(utils.DateOnlyLayout),
				"current_date":  today.Format(utils.DateOnlyLayout),
			},
		)
	}

	contractStartDate := ContractStartDate(date)
	return &contractStartDate, nil
}
