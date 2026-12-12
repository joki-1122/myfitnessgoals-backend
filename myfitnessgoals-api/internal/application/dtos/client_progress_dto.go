package dtos

import (
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

type ClientBodyMeasurementDTO struct {
	ID               string    `json:"id"`
	ClientID         string    `json:"client_id"`
	RecordedBy       string    `json:"recorded_by"`
	RecordedAt       time.Time `json:"recorded_at"`
	WeightInGrams    *int      `json:"weight_in_grams,omitempty"`
	WaistMillimeters *int      `json:"waist_millimeters,omitempty"`
	HipMillimeters   *int      `json:"hip_millimeters,omitempty"`
	BodyFatPercent   *float64  `json:"body_fat_percent,omitempty"`
	Notes            string    `json:"notes,omitempty"`
}

type ClientReadinessEntryDTO struct {
	ID            string    `json:"id"`
	ClientID      string    `json:"client_id"`
	RecordedBy    string    `json:"recorded_by"`
	SleepQuality  int       `json:"sleep_quality"`
	SorenessLevel int       `json:"soreness_level"`
	StressLevel   int       `json:"stress_level"`
	EnergyLevel   int       `json:"energy_level"`
	Notes         string    `json:"notes,omitempty"`
	RecordedAt    time.Time `json:"recorded_at"`
}

type ClientGoalPhaseDTO struct {
	ID        string     `json:"id"`
	ClientID  string     `json:"client_id"`
	CreatedBy string     `json:"created_by"`
	Phase     string     `json:"phase"`
	StartDate time.Time  `json:"start_date"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	Notes     string     `json:"notes,omitempty"`
}

func ToClientBodyMeasurementDTO(entity *entities.ClientBodyMeasurement) *ClientBodyMeasurementDTO {
	if entity == nil {
		return nil
	}
	return &ClientBodyMeasurementDTO{
		ID:               entity.ID.String(),
		ClientID:         entity.ClientID.String(),
		RecordedBy:       entity.RecordedBy.String(),
		RecordedAt:       entity.RecordedAt,
		WeightInGrams:    entity.WeightInGrams,
		WaistMillimeters: entity.WaistMillimeters,
		HipMillimeters:   entity.HipMillimeters,
		BodyFatPercent:   entity.BodyFatPercent,
		Notes:            entity.Notes,
	}
}

func ToClientBodyMeasurementDTOs(entitiesList []entities.ClientBodyMeasurement) []ClientBodyMeasurementDTO {
	result := make([]ClientBodyMeasurementDTO, 0, len(entitiesList))
	for i := range entitiesList {
		dto := ToClientBodyMeasurementDTO(&entitiesList[i])
		if dto != nil {
			result = append(result, *dto)
		}
	}
	return result
}

func ToClientReadinessEntryDTO(entity *entities.ClientReadinessEntry) *ClientReadinessEntryDTO {
	if entity == nil {
		return nil
	}
	return &ClientReadinessEntryDTO{
		ID:            entity.ID.String(),
		ClientID:      entity.ClientID.String(),
		RecordedBy:    entity.RecordedBy.String(),
		SleepQuality:  entity.SleepQuality,
		SorenessLevel: entity.SorenessLevel,
		StressLevel:   entity.StressLevel,
		EnergyLevel:   entity.EnergyLevel,
		Notes:         entity.Notes,
		RecordedAt:    entity.RecordedAt,
	}
}

func ToClientReadinessEntryDTOs(entitiesList []entities.ClientReadinessEntry) []ClientReadinessEntryDTO {
	result := make([]ClientReadinessEntryDTO, 0, len(entitiesList))
	for i := range entitiesList {
		dto := ToClientReadinessEntryDTO(&entitiesList[i])
		if dto != nil {
			result = append(result, *dto)
		}
	}
	return result
}

func ToClientGoalPhaseDTO(entity *entities.ClientGoalPhase) *ClientGoalPhaseDTO {
	if entity == nil {
		return nil
	}
	return &ClientGoalPhaseDTO{
		ID:        entity.ID.String(),
		ClientID:  entity.ClientID.String(),
		CreatedBy: entity.CreatedBy.String(),
		Phase:     entity.Phase,
		StartDate: entity.StartDate,
		EndDate:   entity.EndDate,
		Notes:     entity.Notes,
	}
}

func ToClientGoalPhaseDTOs(entitiesList []entities.ClientGoalPhase) []ClientGoalPhaseDTO {
	result := make([]ClientGoalPhaseDTO, 0, len(entitiesList))
	for i := range entitiesList {
		dto := ToClientGoalPhaseDTO(&entitiesList[i])
		if dto != nil {
			result = append(result, *dto)
		}
	}
	return result
}

type ReadinessLabels struct {
	SleepQuality  string `json:"sleep_quality"`
	SorenessLevel string `json:"soreness_level"`
	StressLevel   string `json:"stress_level"`
	EnergyLevel   string `json:"energy_level"`
	Notes         string `json:"notes"`
	Score1        string `json:"score_1"`
	Score2        string `json:"score_2"`
	Score3        string `json:"score_3"`
	Score4        string `json:"score_4"`
	Score5        string `json:"score_5"`
}

type ClientReadinessEntryLocalizedDTO struct {
	ID            string          `json:"id"`
	ClientID      string          `json:"client_id"`
	RecordedBy    string          `json:"recorded_by"`
	Labels        ReadinessLabels `json:"labels"`
	SleepQuality  int             `json:"sleep_quality"`
	SorenessLevel int             `json:"soreness_level"`
	StressLevel   int             `json:"stress_level"`
	EnergyLevel   int             `json:"energy_level"`
	Notes         string          `json:"notes,omitempty"`
	RecordedAt    time.Time       `json:"recorded_at"`
}

func ToClientReadinessEntryLocalizedDTO(entity *entities.ClientReadinessEntry, lang string) *ClientReadinessEntryLocalizedDTO {
	if entity == nil {
		return nil
	}
	return &ClientReadinessEntryLocalizedDTO{
		ID:         entity.ID.String(),
		ClientID:   entity.ClientID.String(),
		RecordedBy: entity.RecordedBy.String(),
		Labels: ReadinessLabels{
			SleepQuality:  localization.Translate(lang, localization.KeyReadinessSleepQuality),
			SorenessLevel: localization.Translate(lang, localization.KeyReadinessSorenessLevel),
			StressLevel:   localization.Translate(lang, localization.KeyReadinessStressLevel),
			EnergyLevel:   localization.Translate(lang, localization.KeyReadinessEnergyLevel),
			Notes:         localization.Translate(lang, localization.KeyReadinessNotes),
			Score1:        localization.Translate(lang, localization.KeyReadinessScore1),
			Score2:        localization.Translate(lang, localization.KeyReadinessScore2),
			Score3:        localization.Translate(lang, localization.KeyReadinessScore3),
			Score4:        localization.Translate(lang, localization.KeyReadinessScore4),
			Score5:        localization.Translate(lang, localization.KeyReadinessScore5),
		},
		SleepQuality:  entity.SleepQuality,
		SorenessLevel: entity.SorenessLevel,
		StressLevel:   entity.StressLevel,
		EnergyLevel:   entity.EnergyLevel,
		Notes:         entity.Notes,
		RecordedAt:    entity.RecordedAt,
	}
}

func ToClientReadinessEntryLocalizedDTOs(entitiesList []entities.ClientReadinessEntry, lang string) []ClientReadinessEntryLocalizedDTO {
	result := make([]ClientReadinessEntryLocalizedDTO, 0, len(entitiesList))
	for i := range entitiesList {
		dto := ToClientReadinessEntryLocalizedDTO(&entitiesList[i], lang)
		if dto != nil {
			result = append(result, *dto)
		}
	}
	return result
}
