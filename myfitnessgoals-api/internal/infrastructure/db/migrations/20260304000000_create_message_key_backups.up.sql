CREATE TABLE message_key_backups (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL UNIQUE REFERENCES accounts(id) ON DELETE CASCADE,
    wrapped_key TEXT NOT NULL,
    wrapping_algorithm VARCHAR(100) NOT NULL,
    key_version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_message_key_backups_updated_at
ON message_key_backups (updated_at DESC);
