-- Revert created_by FK back to trainers(id)

ALTER TABLE exercise_templates
DROP CONSTRAINT IF EXISTS fk_exercise_templates_created_by;

ALTER TABLE exercise_templates
ADD CONSTRAINT fk_exercise_templates_created_by
FOREIGN KEY (created_by) REFERENCES trainers(id) ON DELETE SET NULL;
