package requests

import (
	"errors"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

var validQueueStatuses = map[string]bool{
	string(entities.PaymentStatusFailed):   true,
	string(entities.PaymentStatusCanceled): true,
	string(entities.PaymentStatusPending):  true,
}

var validInvoiceStatuses = map[string]bool{
	string(entities.PaymentStatusFailed):    true,
	string(entities.PaymentStatusCanceled):  true,
	string(entities.PaymentStatusPending):   true,
	string(entities.PaymentStatusSucceeded): true,
	string(entities.PaymentStatusRefunded):  true,
}

type PaymentQueueRequest struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Status   string `query:"status"` // optional: failed | canceled | pending
	Search   string `query:"search"` // ILIKE on trainer email or name
	From     *int64 `query:"from"`   // Unix milliseconds
	To       *int64 `query:"to"`     // Unix milliseconds
}

func (r *PaymentQueueRequest) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

func (r *PaymentQueueRequest) GetPageSize() int {
	if r.PageSize < 1 {
		return 20
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

func (r *PaymentQueueRequest) GetStatuses() []string {
	if r.Status == "" {
		return []string{
			string(entities.PaymentStatusFailed),
			string(entities.PaymentStatusCanceled),
			string(entities.PaymentStatusPending),
		}
	}
	return []string{r.Status}
}

func (r *PaymentQueueRequest) GetFrom() *time.Time {
	if r.From == nil {
		return nil
	}
	t := time.UnixMilli(*r.From).UTC()
	return &t
}

func (r *PaymentQueueRequest) GetTo() *time.Time {
	if r.To == nil {
		return nil
	}
	t := time.UnixMilli(*r.To).UTC()
	return &t
}

func (r *PaymentQueueRequest) Validate() error {
	if r.Status != "" && !validQueueStatuses[r.Status] {
		return errors.New("invalid status: must be failed, canceled, or pending")
	}
	if r.From != nil && r.To != nil && *r.From >= *r.To {
		return errors.New("from must be before to")
	}
	return nil
}

// invoicePaginationBase holds the shared fields and methods for invoice list requests.
type invoicePaginationBase struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Status   string `query:"status"` // optional: failed | canceled | pending | succeeded | refunded
	From     *int64 `query:"from"`   // Unix milliseconds
	To       *int64 `query:"to"`     // Unix milliseconds
}

func (r *invoicePaginationBase) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

func (r *invoicePaginationBase) GetPageSize() int {
	if r.PageSize < 1 {
		return 20
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

func (r *invoicePaginationBase) GetStatuses() []string {
	if r.Status == "" {
		return []string{
			string(entities.PaymentStatusFailed),
			string(entities.PaymentStatusCanceled),
			string(entities.PaymentStatusPending),
			string(entities.PaymentStatusSucceeded),
			string(entities.PaymentStatusRefunded),
		}
	}
	return []string{r.Status}
}

func (r *invoicePaginationBase) GetFrom() *time.Time {
	if r.From == nil {
		return nil
	}
	t := time.UnixMilli(*r.From).UTC()
	return &t
}

func (r *invoicePaginationBase) GetTo() *time.Time {
	if r.To == nil {
		return nil
	}
	t := time.UnixMilli(*r.To).UTC()
	return &t
}

func (r *invoicePaginationBase) Validate() error {
	if r.Status != "" && !validInvoiceStatuses[r.Status] {
		return errors.New("invalid status: must be failed, canceled, pending, succeeded, or refunded")
	}
	if r.From != nil && r.To != nil && *r.From >= *r.To {
		return errors.New("from must be before to")
	}
	return nil
}

// InvoiceListRequest supports all payment statuses for the full invoice listing.
type InvoiceListRequest struct {
	invoicePaginationBase
	Search string `query:"search"` // ILIKE on trainer email or name
}

// TrainerInvoicesRequest is for paginated per-trainer billing history.
type TrainerInvoicesRequest struct {
	invoicePaginationBase
}
