ALTER TABLE accounts
DROP COLUMN IF EXISTS can_view_internal_trainers;

DROP INDEX IF EXISTS idx_trainers_is_internal;

ALTER TABLE trainers
DROP COLUMN IF EXISTS is_internal;
