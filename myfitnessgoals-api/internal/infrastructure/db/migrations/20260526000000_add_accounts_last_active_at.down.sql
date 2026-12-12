DROP INDEX IF EXISTS idx_accounts_last_active;
ALTER TABLE accounts DROP COLUMN IF EXISTS last_active_at;
