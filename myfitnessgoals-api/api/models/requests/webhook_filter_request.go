package requests

import (
	"errors"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

type WebhookFilterRequest struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	From     *int64 `query:"from"`     // Unix milliseconds
	To       *int64 `query:"to"`       // Unix milliseconds
	Category string `query:"category"` // checkout | subscription | invoice
}

func (r *WebhookFilterRequest) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

func (r *WebhookFilterRequest) GetPageSize() int {
	if r.PageSize < 1 {
		return 20
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

func (r *WebhookFilterRequest) GetFrom() *time.Time {
	if r.From == nil {
		return nil
	}
	t := time.UnixMilli(*r.From).UTC()
	return &t
}

func (r *WebhookFilterRequest) GetTo() *time.Time {
	if r.To == nil {
		return nil
	}
	t := time.UnixMilli(*r.To).UTC()
	return &t
}

func (r *WebhookFilterRequest) Validate() error {
	if r.Category != "" && !entities.ValidWebhookCategories[r.Category] {
		return errors.New("invalid category: must be checkout, subscription, or invoice")
	}
	if r.From != nil && r.To != nil && *r.From >= *r.To {
		return errors.New("from must be before to")
	}
	return nil
}
