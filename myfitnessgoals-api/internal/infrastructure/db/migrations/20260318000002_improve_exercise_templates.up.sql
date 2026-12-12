-- +migrate Up
ALTER TABLE exercise_templates RENAME COLUMN name TO name_en;
ALTER TABLE exercise_templates RENAME COLUMN description TO description_en;
ALTER TABLE exercise_templates ADD COLUMN name_hr VARCHAR(50) NOT NULL DEFAULT '';
ALTER TABLE exercise_templates ADD COLUMN description_hr VARCHAR(500) NOT NULL DEFAULT '';
ALTER TABLE exercise_templates ADD COLUMN image_url VARCHAR(255);

CREATE INDEX idx_exercise_templates_primary_muscle_groups ON exercise_templates USING GIN (primary_muscle_groups);
CREATE INDEX idx_exercise_templates_equipments ON exercise_templates USING GIN (equipments);
