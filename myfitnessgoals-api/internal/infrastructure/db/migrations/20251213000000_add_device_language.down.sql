-- Remove device_language column from accounts table
ALTER TABLE accounts DROP COLUMN IF EXISTS device_language;
