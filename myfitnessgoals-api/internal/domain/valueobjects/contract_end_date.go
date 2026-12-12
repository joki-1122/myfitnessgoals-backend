package valueobjects

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/utils"
)

type ContractEndDate time.Time

func NewContractEndDate(endDate string) (*ContractEndDate, error) {
	date, err := utils.ParseDateOnly(endDate)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if date.Before(today) {
		return nil, errors.NewValidationError(
			errors.ErrContractDateInPast,
			"contract_end_date_in_past",
			map[string]interface{}{
				"field":         "end_date",
				"provided_date": date.Format(utils.DateOnlyLayout),
				"current_date":  today.Format(utils.DateOnlyLayout),
			},
		)
	}

	contractEndDate := ContractEndDate(date)
	return &contractEndDate, nil
}
