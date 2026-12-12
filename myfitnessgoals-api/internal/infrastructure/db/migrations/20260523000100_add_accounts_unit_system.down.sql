-- Remove unit_system column from accounts table.
ALTER TABLE accounts DROP COLUMN IF EXISTS unit_system;
