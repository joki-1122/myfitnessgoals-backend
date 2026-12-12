-- Revert client_readiness_entries table changes

-- Step 1: Drop the new foreign key constraint
ALTER TABLE client_readiness_entries DROP CONSTRAINT IF EXISTS client_readiness_entries_recorded_by_user_id_fkey;

-- Step 2: Rename column back from recorded_by_user_id to recorded_by_trainer
ALTER TABLE client_readiness_entries RENAME COLUMN recorded_by_user_id TO recorded_by_trainer;

-- Step 3: Add back the old foreign key constraint referencing trainers table
ALTER TABLE client_readiness_entries 
ADD CONSTRAINT client_readiness_entries_recorded_by_trainer_fkey 
FOREIGN KEY (recorded_by_trainer) REFERENCES trainers(id) ON DELETE CASCADE;
