package dtos

type WorkoutImportErrorDto struct {
	WorkoutTitle string `json:"workout_title"`
	StartTime    string `json:"start_time"`
	Error        string `json:"error"`
}

type WorkoutImportResultDto struct {
	TotalWorkouts     int                     `json:"total_workouts"`
	Imported          int                     `json:"imported"`
	SkippedDuplicates int                     `json:"skipped_duplicates"`
	Failed            int                     `json:"failed"`
	Errors            []WorkoutImportErrorDto `json:"errors"`
}
