DROP INDEX IF EXISTS idx_accounts_country;

ALTER TABLE accounts
DROP COLUMN IF EXISTS country;
