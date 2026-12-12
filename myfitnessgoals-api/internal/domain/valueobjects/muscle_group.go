package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type MuscleGroup string

const (
	MuscleGroupAbdominals MuscleGroup = "abdominals"
	MuscleGroupShoulders  MuscleGroup = "shoulders"
	MuscleGroupBiceps     MuscleGroup = "biceps"
	MuscleGroupTriceps    MuscleGroup = "triceps"
	MuscleGroupForearms   MuscleGroup = "forearms"
	MuscleGroupQuadriceps MuscleGroup = "quadriceps"
	MuscleGroupHamstrings MuscleGroup = "hamstrings"
	MuscleGroupCalves     MuscleGroup = "calves"
	MuscleGroupGlutes     MuscleGroup = "glutes"
	MuscleGroupAbductors  MuscleGroup = "abductors"
	MuscleGroupAdductors  MuscleGroup = "adductors"
	MuscleGroupLats       MuscleGroup = "lats"
	MuscleGroupUpperBack  MuscleGroup = "upper_back"
	MuscleGroupTraps      MuscleGroup = "traps"
	MuscleGroupLowerBack  MuscleGroup = "lower_back"
	MuscleGroupChest      MuscleGroup = "chest"
	MuscleGroupCardio     MuscleGroup = "cardio"
	MuscleGroupNeck       MuscleGroup = "neck"
	MuscleGroupFullBody   MuscleGroup = "full_body"
	MuscleGroupOther      MuscleGroup = "other"

	// Deprecated: legacy values accepted during migration period.
	// Remove once DB migration and all clients (mobile + web) are updated.
	muscleGroupArms MuscleGroup = "arms"
	muscleGroupBack MuscleGroup = "back"
	muscleGroupLegs MuscleGroup = "legs"
	muscleGroupCore MuscleGroup = "core"
)

func NewMuscleGroup(name string) (MuscleGroup, error) {
	mg := MuscleGroup(name)
	if !mg.IsValid() {
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_muscle_group", map[string]interface{}{
			"value": name,
		})
	}

	return mg, nil
}

func (m MuscleGroup) IsValid() bool {
	switch m {
	case MuscleGroupAbdominals, MuscleGroupShoulders, MuscleGroupBiceps,
		MuscleGroupTriceps, MuscleGroupForearms, MuscleGroupQuadriceps,
		MuscleGroupHamstrings, MuscleGroupCalves, MuscleGroupGlutes,
		MuscleGroupAbductors, MuscleGroupAdductors, MuscleGroupLats,
		MuscleGroupUpperBack, MuscleGroupTraps, MuscleGroupLowerBack,
		MuscleGroupChest, MuscleGroupCardio, MuscleGroupNeck,
		MuscleGroupFullBody, MuscleGroupOther,
		// Deprecated legacy values — kept valid until migration + client updates complete
		muscleGroupArms, muscleGroupBack, muscleGroupLegs, muscleGroupCore:
		return true
	default:
		return false
	}
}

func (m MuscleGroup) String() string {
	return string(m)
}
