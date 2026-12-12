package requests

type PaginationRequest struct {
	Page               int     `json:"page" query:"page"`
	PageSize           int     `json:"page_size" query:"page_size"`
	Search             string  `json:"search" query:"search"`
	Status             string  `json:"status" query:"status"`
	SubscriptionFilter string  `json:"subscription_filter" query:"subscription_filter"`
	Assigned           *string `json:"assigned" query:"assigned"`
	UserId             string  `json:"user_id" query:"user_id"`
	CreatedBy          string  `json:"created_by" query:"created_by"`
	MuscleGroup        string  `json:"muscle_group" query:"muscle_group"`
	Equipment          string  `json:"equipment" query:"equipment"`
	Mine               *bool   `json:"mine" query:"mine"`
	DateFrom           string  `json:"date_from" query:"date_from"`
	DateTo             string  `json:"date_to" query:"date_to"`
	TrainerId          string  `json:"trainer_id" query:"trainer_id"`
	Unassigned         *bool   `json:"unassigned" query:"unassigned"`
}

func (r *PaginationRequest) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

func (r *PaginationRequest) GetPageSize() int {
	if r.PageSize < 1 {
		return 10
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

func (r *PaginationRequest) GetOffset() int {
	return (r.GetPage() - 1) * r.GetPageSize()
}

func (r *PaginationRequest) GetSearch() string {
	return r.Search
}

func (r *PaginationRequest) GetStatus() string {
	return r.Status
}

func (r *PaginationRequest) GetAssigned() *string {
	return r.Assigned
}

func (r *PaginationRequest) GetUserId() string {
	return r.UserId
}

func (r *PaginationRequest) GetCreatedBy() string {
	return r.CreatedBy
}

func (r *PaginationRequest) GetMuscleGroup() string {
	return r.MuscleGroup
}

func (r *PaginationRequest) GetEquipment() string {
	return r.Equipment
}

func (r *PaginationRequest) GetMine() *bool {
	return r.Mine
}

func (r *PaginationRequest) GetSubscriptionFilter() string {
	return r.SubscriptionFilter
}

func (r *PaginationRequest) GetDateFrom() string {
	return r.DateFrom
}

func (r *PaginationRequest) GetDateTo() string {
	return r.DateTo
}

func (r *PaginationRequest) GetTrainerId() string {
	return r.TrainerId
}

func (r *PaginationRequest) GetUnassigned() bool {
	return r.Unassigned != nil && *r.Unassigned
}
