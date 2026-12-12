-- Change created_by FK from trainers(id) to accounts(id) so both trainers and clients can create templates

ALTER TABLE exercise_templates
DROP CONSTRAINT IF EXISTS fk_exercise_templates_created_by;

ALTER TABLE exercise_templates
ADD CONSTRAINT fk_exercise_templates_created_by
FOREIGN KEY (created_by) REFERENCES accounts(id) ON DELETE SET NULL;
