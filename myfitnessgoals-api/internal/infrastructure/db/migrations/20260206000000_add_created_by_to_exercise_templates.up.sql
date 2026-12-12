-- Add created_by column to exercise_templates table
-- NULL values indicate system/seed templates (not owned by any trainer)

ALTER TABLE exercise_templates
ADD COLUMN created_by UUID;

-- Add index for efficient filtering by creator
CREATE INDEX idx_exercise_templates_created_by ON exercise_templates (created_by);

-- Add foreign key constraint to trainers table (nullable)
ALTER TABLE exercise_templates
ADD CONSTRAINT fk_exercise_templates_created_by
FOREIGN KEY (created_by) REFERENCES trainers(id) ON DELETE SET NULL;
