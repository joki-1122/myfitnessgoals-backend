package requests

type GetClientHistorySummaryRequest struct {
	Period   string `query:"period"`
	Timezone string `query:"timezone"`
	From     string `query:"from"`
	To       string `query:"to"`
}

func (r *GetClientHistorySummaryRequest) GetTimezone() string {
	if r.Timezone == "" {
		return "UTC"
	}
	return r.Timezone
}
