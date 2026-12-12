-- Remove consent timestamp columns from accounts table
ALTER TABLE accounts DROP COLUMN IF EXISTS terms_accepted_at;
ALTER TABLE accounts DROP COLUMN IF EXISTS privacy_accepted_at;
