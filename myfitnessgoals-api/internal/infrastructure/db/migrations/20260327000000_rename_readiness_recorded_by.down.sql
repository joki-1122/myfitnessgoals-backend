-- Revert: rename recorded_by back to recorded_by_trainer on client_readiness_entries.

ALTER TABLE client_readiness_entries DROP CONSTRAINT IF EXISTS client_readiness_entries_recorded_by_fkey;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'client_readiness_entries' AND column_name = 'recorded_by') THEN
        ALTER TABLE client_readiness_entries RENAME COLUMN recorded_by TO recorded_by_trainer;
    END IF;
END $$;

ALTER TABLE client_readiness_entries
ADD CONSTRAINT client_readiness_entries_recorded_by_trainer_fkey
FOREIGN KEY (recorded_by_trainer) REFERENCES trainers(id) ON DELETE CASCADE;
