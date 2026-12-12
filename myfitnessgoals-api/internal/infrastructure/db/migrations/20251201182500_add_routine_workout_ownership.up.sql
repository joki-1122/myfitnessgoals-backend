ALTER TABLE routines
ADD COLUMN IF NOT EXISTS user_id UUID,
ADD COLUMN IF NOT EXISTS created_by UUID;

-- Update created_by for existing routines (set to first trainer as default)
UPDATE routines
SET created_by = (SELECT id FROM trainers ORDER BY created_at ASC LIMIT 1)
WHERE created_by IS NULL;

-- Make created_by NOT NULL after backfill
ALTER TABLE routines
ALTER COLUMN created_by SET NOT NULL;

-- Create indexes for routines
CREATE INDEX IF NOT EXISTS idx_routines_user_id ON routines(user_id);
CREATE INDEX IF NOT EXISTS idx_routines_created_by ON routines(created_by);

-- Add ownership tracking to workouts table
ALTER TABLE workouts
ADD COLUMN IF NOT EXISTS user_id UUID;

-- Update user_id for existing workouts (set to first client as default)
UPDATE workouts
SET user_id = (SELECT id FROM clients ORDER BY created_at ASC LIMIT 1)
WHERE user_id IS NULL;

-- Make user_id NOT NULL after backfill
ALTER TABLE workouts
ALTER COLUMN user_id SET NOT NULL;

-- Create index for workouts
CREATE INDEX IF NOT EXISTS idx_workouts_user_id ON workouts(user_id);
