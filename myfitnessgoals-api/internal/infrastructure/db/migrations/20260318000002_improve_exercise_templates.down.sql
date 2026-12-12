-- +migrate Down
DROP INDEX IF EXISTS idx_exercise_templates_equipments;
DROP INDEX IF EXISTS idx_exercise_templates_primary_muscle_groups;

ALTER TABLE exercise_templates DROP COLUMN image_url;
ALTER TABLE exercise_templates DROP COLUMN description_hr;
ALTER TABLE exercise_templates DROP COLUMN name_hr;
ALTER TABLE exercise_templates RENAME COLUMN description_en TO description;
ALTER TABLE exercise_templates RENAME COLUMN name_en TO name;
