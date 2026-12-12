-- Update client_readiness_entries table to support both client and trainer recording
-- Rename column and update foreign key to reference accounts table

-- Step 1: Drop the old foreign key constraint
ALTER TABLE client_readiness_entries DROP CONSTRAINT IF EXISTS client_readiness_entries_recorded_by_trainer_fkey;

-- Step 2: Rename column from recorded_by_trainer to recorded_by_user_id
ALTER TABLE client_readiness_entries RENAME COLUMN recorded_by_trainer TO recorded_by_user_id;

-- Step 3: Add new foreign key constraint referencing accounts table
ALTER TABLE client_readiness_entries 
ADD CONSTRAINT client_readiness_entries_recorded_by_user_id_fkey 
FOREIGN KEY (recorded_by_user_id) REFERENCES accounts(id) ON DELETE CASCADE;
