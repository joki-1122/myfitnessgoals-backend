-- Update client_body_measurements and client_goal_phases tables to support both client and trainer recording
-- Rename columns and update foreign keys to reference accounts table

-- Step 1: Drop the old foreign key constraint on client_body_measurements
ALTER TABLE client_body_measurements DROP CONSTRAINT IF EXISTS client_body_measurements_recorded_by_trainer_fkey;

-- Step 2: Rename column from recorded_by_trainer to recorded_by
ALTER TABLE client_body_measurements RENAME COLUMN recorded_by_trainer TO recorded_by;

-- Step 3: Add new foreign key constraint referencing accounts table
ALTER TABLE client_body_measurements
ADD CONSTRAINT client_body_measurements_recorded_by_fkey
FOREIGN KEY (recorded_by) REFERENCES accounts(id) ON DELETE CASCADE;

-- Step 4: Drop the old foreign key constraint on client_goal_phases
ALTER TABLE client_goal_phases DROP CONSTRAINT IF EXISTS client_goal_phases_created_by_trainer_fkey;

-- Step 5: Rename column from created_by_trainer to created_by
ALTER TABLE client_goal_phases RENAME COLUMN created_by_trainer TO created_by;

-- Step 6: Add new foreign key constraint referencing accounts table
ALTER TABLE client_goal_phases
ADD CONSTRAINT client_goal_phases_created_by_fkey
FOREIGN KEY (created_by) REFERENCES accounts(id) ON DELETE CASCADE;
