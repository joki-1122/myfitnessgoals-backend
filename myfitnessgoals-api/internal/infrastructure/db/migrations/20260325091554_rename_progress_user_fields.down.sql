-- Rollback: Restore original trainer-specific columns and constraints

-- Step 1: Drop the new foreign key constraint on client_body_measurements
ALTER TABLE client_body_measurements DROP CONSTRAINT IF EXISTS client_body_measurements_recorded_by_fkey;

-- Step 2: Rename column back from recorded_by to recorded_by_trainer
ALTER TABLE client_body_measurements RENAME COLUMN recorded_by TO recorded_by_trainer;

-- Step 3: Add back foreign key constraint referencing trainers table
ALTER TABLE client_body_measurements
ADD CONSTRAINT client_body_measurements_recorded_by_trainer_fkey
FOREIGN KEY (recorded_by_trainer) REFERENCES trainers(id) ON DELETE CASCADE;

-- Step 4: Drop the new foreign key constraint on client_goal_phases
ALTER TABLE client_goal_phases DROP CONSTRAINT IF EXISTS client_goal_phases_created_by_fkey;

-- Step 5: Rename column back from created_by to created_by_trainer
ALTER TABLE client_goal_phases RENAME COLUMN created_by TO created_by_trainer;

-- Step 6: Add back foreign key constraint referencing trainers table
ALTER TABLE client_goal_phases
ADD CONSTRAINT client_goal_phases_created_by_trainer_fkey
FOREIGN KEY (created_by_trainer) REFERENCES trainers(id) ON DELETE CASCADE;
