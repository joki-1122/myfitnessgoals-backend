package valueobjects

// ActivityAction is the kind of mutation an activity entry records.
type ActivityAction string

const (
	ActivityActionCreated ActivityAction = "created"
	ActivityActionUpdated ActivityAction = "updated"
	ActivityActionDeleted ActivityAction = "deleted"
)

// ActivityResourceType is the kind of resource an activity entry refers to.
// Sets are intentionally absent — set-level mutations are not recorded.
type ActivityResourceType string

const (
	ActivityResourceWorkout  ActivityResourceType = "workout"
	ActivityResourceRoutine  ActivityResourceType = "routine"
	ActivityResourceExercise ActivityResourceType = "exercise"
	ActivityResourceProgram  ActivityResourceType = "program"
)
