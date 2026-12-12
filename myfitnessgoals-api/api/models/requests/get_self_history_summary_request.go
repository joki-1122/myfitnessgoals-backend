package requests

type GetSelfHistorySummaryRequest struct {
	Period   string `query:"period"`
	Timezone string `query:"timezone"`
	From     string `query:"from"`
	To       string `query:"to"`
}

func (r *GetSelfHistorySummaryRequest) GetTimezone() string {
	if r.Timezone == "" {
		return "UTC"
	}
	return r.Timezone
}
