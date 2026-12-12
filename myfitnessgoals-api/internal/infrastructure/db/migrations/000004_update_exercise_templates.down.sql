-- +migrate Down
-- SQL Down Migration to revert changes and restore the old columns in exercise_templates


-- Drop the new columns
ALTER TABLE exercise_templates
  DROP COLUMN IF EXISTS primary_muscle_groups,
  DROP COLUMN IF EXISTS secondary_muscle_groups,
  DROP COLUMN IF EXISTS equipments;

-- Add back the old columns with the original type
ALTER TABLE exercise_templates
  ADD COLUMN primary_muscle_group varchar(50) NOT NULL,
  ADD COLUMN secondary_muscle_group varchar(50) NOT NULL,
  ADD COLUMN equipment varchar(50) NOT NULL;
