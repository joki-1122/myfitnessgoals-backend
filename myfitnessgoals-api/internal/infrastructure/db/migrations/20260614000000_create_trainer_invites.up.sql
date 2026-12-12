-- #356: each trainer has a personal invite code. A client who signs up (or
-- opens the link while logged in) with the code gets a pending contract with
-- that trainer. Signups are kept for reporting.
CREATE TABLE trainer_invites (
    trainer_id UUID PRIMARY KEY REFERENCES trainers(id) ON DELETE CASCADE,
    code VARCHAR(16) NOT NULL UNIQUE,
    contract_months INT NOT NULL DEFAULT 1 CHECK (contract_months BETWEEN 1 AND 12),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE trainer_invite_signups (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id) ON DELETE CASCADE,
    client_id UUID NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    contract_id UUID NULL REFERENCES training_contracts(id) ON DELETE SET NULL,
    code VARCHAR(16) NOT NULL,
    source VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trainer_invite_signups_trainer_created ON trainer_invite_signups (trainer_id, created_at);
CREATE INDEX idx_trainer_invite_signups_client ON trainer_invite_signups (client_id);
