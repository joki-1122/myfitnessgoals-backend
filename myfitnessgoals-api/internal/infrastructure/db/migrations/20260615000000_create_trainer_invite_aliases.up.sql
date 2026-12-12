-- #371: trainers can replace their invite code with a personal one. Previous
-- codes are kept here so links and codes already shared keep working.
CREATE TABLE trainer_invite_aliases (
    code VARCHAR(16) PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trainer_invite_aliases_trainer_created ON trainer_invite_aliases (trainer_id, created_at);
