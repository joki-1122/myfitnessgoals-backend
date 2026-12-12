ALTER TABLE trainer_affiliates
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'active',
    ADD COLUMN commission_percentage NUMERIC(5,2) NOT NULL DEFAULT 0,
    ADD COLUMN rejected_at TIMESTAMP NULL;

UPDATE trainer_affiliates
SET status = CASE
    WHEN is_active = TRUE THEN 'active'
    WHEN contract_accepted_at IS NOT NULL THEN 'active'
    ELSE 'pending'
END;

ALTER TABLE trainer_affiliates
    ADD CONSTRAINT trainer_affiliates_status_check CHECK (status IN ('pending', 'active', 'rejected')),
    ADD CONSTRAINT trainer_affiliates_commission_percentage_check CHECK (commission_percentage >= 0 AND commission_percentage <= 20);

CREATE INDEX idx_trainer_affiliates_status ON trainer_affiliates (status);
