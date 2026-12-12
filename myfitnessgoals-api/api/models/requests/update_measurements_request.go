package requests

import "myfitnessgoals-api/internal/application/commands"

type UpdateMeasurementsRequest struct {
	WeightInGrams       int `json:"weight_in_grams"`
	HeightInMillimeters int `json:"height_in_millimeters"`
}

func (r *UpdateMeasurementsRequest) ToCommand() *commands.UpdateMeasurementsCommand {
	return &commands.UpdateMeasurementsCommand{
		WeightInGrams:       r.WeightInGrams,
		HeightInMillimeters: r.HeightInMillimeters,
	}
}
