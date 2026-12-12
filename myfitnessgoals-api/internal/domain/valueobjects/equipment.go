package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type Equipment string

const (
	EquipmentNone           Equipment = "none"
	EquipmentBarbell        Equipment = "barbell"
	EquipmentDumbbell       Equipment = "dumbbell"
	EquipmentKettlebell     Equipment = "kettlebell"
	EquipmentMachine        Equipment = "machine"
	EquipmentPlate          Equipment = "plate"
	EquipmentResistanceBand Equipment = "resistance_band"
	EquipmentSuspension     Equipment = "suspension"
	EquipmentOther          Equipment = "other"

	// Deprecated: legacy values accepted during migration period.
	// Remove once DB migration and all clients (mobile + web) are updated.
	equipmentDumbbells  Equipment = "dumbbells"
	equipmentBodyweight Equipment = "bodyweight"
	equipmentPullUpBar  Equipment = "pull-up_bar"
	equipmentBench      Equipment = "bench"
	equipmentCable      Equipment = "cable"
	equipmentTRX        Equipment = "trx"
)

func NewEquipment(name string) (Equipment, error) {
	e := Equipment(name)
	if !e.IsValid() {
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_equipment", map[string]interface{}{
			"value": name,
		})
	}
	return e, nil
}

func (e Equipment) IsValid() bool {
	switch e {
	case EquipmentNone, EquipmentBarbell, EquipmentDumbbell,
		EquipmentKettlebell, EquipmentMachine, EquipmentPlate,
		EquipmentResistanceBand, EquipmentSuspension, EquipmentOther,
		// Deprecated legacy values — kept valid until migration + client updates complete
		equipmentDumbbells, equipmentBodyweight, equipmentPullUpBar,
		equipmentBench, equipmentCable, equipmentTRX:
		return true
	default:
		return false
	}
}

func (e Equipment) String() string {
	return string(e)
}
