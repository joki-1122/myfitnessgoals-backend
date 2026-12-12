-- +migrate Up
-- Migrate legacy muscle group values to the new granular taxonomy.
--
-- Old → New mapping:
--   arms  → biceps (all generic arm exercises default to biceps)
--   back  → lats   (generic back → lats as the most common back target)
--   legs  → quadriceps (generic legs → quadriceps)
--   core  → abdominals

-- Primary muscle groups
UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'arms', 'biceps')
WHERE 'arms' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'back', 'lats')
WHERE 'back' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'legs', 'quadriceps')
WHERE 'legs' = ANY(primary_muscle_groups);

UPDATE exercise_templates
SET primary_muscle_groups = array_replace(primary_muscle_groups, 'core', 'abdominals')
WHERE 'core' = ANY(primary_muscle_groups);

-- Secondary muscle groups
UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'arms', 'biceps')
WHERE 'arms' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'back', 'lats')
WHERE 'back' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'legs', 'quadriceps')
WHERE 'legs' = ANY(secondary_muscle_groups);

UPDATE exercise_templates
SET secondary_muscle_groups = array_replace(secondary_muscle_groups, 'core', 'abdominals')
WHERE 'core' = ANY(secondary_muscle_groups);
