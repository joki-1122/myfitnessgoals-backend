-- +migrate Down
-- Revert granular muscle groups back to legacy values.

-- Primary muscle groups
UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'biceps', 'arms')
WHERE 'biceps' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'triceps', 'arms')
WHERE 'triceps' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'forearms', 'arms')
WHERE 'forearms' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'lats', 'back')
WHERE 'lats' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'upper_back', 'back')
WHERE 'upper_back' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'lower_back', 'back')
WHERE 'lower_back' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'traps', 'back')
WHERE 'traps' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'quadriceps', 'legs')
WHERE 'quadriceps' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'hamstrings', 'legs')
WHERE 'hamstrings' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'abdominals', 'core')
WHERE 'abdominals' = ANY(primary_muscle_groups);

-- Secondary muscle groups
UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'biceps', 'arms')
WHERE 'biceps' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'triceps', 'arms')
WHERE 'triceps' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'forearms', 'arms')
WHERE 'forearms' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'lats', 'back')
WHERE 'lats' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'upper_back', 'back')
WHERE 'upper_back' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'lower_back', 'back')
WHERE 'lower_back' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'traps', 'back')
WHERE 'traps' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'quadriceps', 'legs')
WHERE 'quadriceps' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'hamstrings', 'legs')
WHERE 'hamstrings' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'abdominals', 'core')
WHERE 'abdominals' = ANY(secondary_muscle_groups);
