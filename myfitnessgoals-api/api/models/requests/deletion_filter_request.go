package requests

import (
	"errors"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

var validDeletionStatuses = map[string]bool{
	entities.DeletionStatusInProgress: true,
	entities.DeletionStatusCompleted:  true,
	entities.DeletionStatusPartial:    true,
	entities.DeletionStatusFailed:     true,
}

var validDeletionAccountTypes = map[string]bool{
	"trainer": true,
	"client":  true,
}

type DeletionFilterRequest struct {
	Page        int    `query:"page"`
	PageSize    int    `query:"page_size"`
	Status      string `query:"status"`       // in_progress | completed | partial | failed
	AccountType string `query:"account_type"` // trainer | client
	Search      string `query:"search"`       // plain email — hashed server-side and matched exactly against email_hash
	From        *int64 `query:"from"`         // Unix milliseconds
	To          *int64 `query:"to"`           // Unix milliseconds
}

func (r *DeletionFilterRequest) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

func (r *DeletionFilterRequest) GetPageSize() int {
	if r.PageSize < 1 {
		return 20
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

func (r *DeletionFilterRequest) GetFrom() *time.Time {
	if r.From == nil {
		return nil
	}
	t := time.UnixMilli(*r.From).UTC()
	return &t
}

func (r *DeletionFilterRequest) GetTo() *time.Time {
	if r.To == nil {
		return nil
	}
	t := time.UnixMilli(*r.To).UTC()
	return &t
}

func (r *DeletionFilterRequest) Validate() error {
	if r.Status != "" && !validDeletionStatuses[r.Status] {
		return errors.New("invalid status: must be in_progress, completed, partial, or failed")
	}
	if r.AccountType != "" && !validDeletionAccountTypes[r.AccountType] {
		return errors.New("invalid account_type: must be trainer or client")
	}
	if r.From != nil && r.To != nil && *r.From >= *r.To {
		return errors.New("from must be before to")
	}
	return nil
}
