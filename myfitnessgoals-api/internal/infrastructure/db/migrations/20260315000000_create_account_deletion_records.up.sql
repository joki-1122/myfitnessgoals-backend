CREATE TABLE account_deletion_records (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL,
    account_type VARCHAR(20) NOT NULL,
    email_hash CHAR(64) NOT NULL,        -- SHA-256(lowercase email), no plaintext PII
    status VARCHAR(20) NOT NULL,
    failed_step VARCHAR(50),
    error_message VARCHAR(500),          -- capped to avoid unbounded external error strings
    requested_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    purge_after TIMESTAMP NOT NULL       -- GDPR retention limit, default 90 days from requested_at
);

CREATE INDEX idx_deletion_records_account_id ON account_deletion_records(account_id);
CREATE INDEX idx_deletion_records_account_type ON account_deletion_records(account_type);
CREATE INDEX idx_deletion_records_email_hash ON account_deletion_records(email_hash);
CREATE INDEX idx_deletion_records_status ON account_deletion_records(status);
CREATE INDEX idx_deletion_records_requested_at ON account_deletion_records(requested_at DESC);
CREATE INDEX idx_deletion_records_purge_after ON account_deletion_records(purge_after);
