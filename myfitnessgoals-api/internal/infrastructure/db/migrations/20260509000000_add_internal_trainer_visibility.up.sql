ALTER TABLE trainers
ADD COLUMN is_internal BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX idx_trainers_is_internal ON trainers(is_internal);

ALTER TABLE accounts
ADD COLUMN can_view_internal_trainers BOOLEAN NOT NULL DEFAULT FALSE;
