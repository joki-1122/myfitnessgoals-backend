-- Remove created_by column from exercise_templates table

ALTER TABLE exercise_templates
DROP CONSTRAINT IF EXISTS fk_exercise_templates_created_by;

DROP INDEX IF EXISTS idx_exercise_templates_created_by;

ALTER TABLE exercise_templates
DROP COLUMN IF EXISTS created_by;
