-- Track when each account was last active on the platform.
-- Seeded at registration (last_active_at = created_at) and bumped by a throttled
-- activity middleware, so the column is never NULL in practice. Existing rows are
-- backfilled with their last known activity (updated_at, falling back to created_at).
ALTER TABLE accounts ADD COLUMN last_active_at TIMESTAMPTZ;

UPDATE accounts SET last_active_at = COALESCE(updated_at, created_at) WHERE last_active_at IS NULL;

ALTER TABLE accounts ALTER COLUMN last_active_at SET NOT NULL;
ALTER TABLE accounts ALTER COLUMN last_active_at SET DEFAULT now();

-- Partial index supports admin dashboard sorting by last activity (sort=last_active),
-- mirroring the synced-table index convention (deleted_at IS NULL).
CREATE INDEX idx_accounts_last_active ON accounts (last_active_at) WHERE deleted_at IS NULL;
