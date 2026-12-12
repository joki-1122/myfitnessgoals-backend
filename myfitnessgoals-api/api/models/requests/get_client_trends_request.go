package requests

type GetClientTrendsRequest struct {
	From        string `query:"from"`
	To          string `query:"to"`
	Granularity string `query:"granularity"`
	Timezone    string `query:"timezone"`
	ExerciseIDs string `query:"exercise_ids"`
}

func (r *GetClientTrendsRequest) GetGranularity() string {
	if r.Granularity == "" {
		return "week"
	}
	return r.Granularity
}

func (r *GetClientTrendsRequest) GetTimezone() string {
	if r.Timezone == "" {
		return "UTC"
	}
	return r.Timezone
}
