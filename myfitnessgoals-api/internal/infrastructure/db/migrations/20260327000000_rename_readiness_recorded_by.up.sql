-- Rename recorded_by_user_id or recorded_by_trainer to recorded_by on client_readiness_entries
-- to match the GORM model and stay consistent with other progress tables.

ALTER TABLE client_readiness_entries DROP CONSTRAINT IF EXISTS client_readiness_entries_recorded_by_user_id_fkey;
ALTER TABLE client_readiness_entries DROP CONSTRAINT IF EXISTS client_readiness_entries_recorded_by_trainer_fkey;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'client_readiness_entries' AND column_name = 'recorded_by_user_id') THEN
        ALTER TABLE client_readiness_entries RENAME COLUMN recorded_by_user_id TO recorded_by;
    ELSIF EXISTS (SELECT 1 FROM information_schema.columns
                  WHERE table_name = 'client_readiness_entries' AND column_name = 'recorded_by_trainer') THEN
        ALTER TABLE client_readiness_entries RENAME COLUMN recorded_by_trainer TO recorded_by;
    END IF;
END $$;

ALTER TABLE client_readiness_entries
ADD CONSTRAINT client_readiness_entries_recorded_by_fkey
FOREIGN KEY (recorded_by) REFERENCES accounts(id) ON DELETE CASCADE;
