ALTER TABLE trainer_affiliates
    ADD COLUMN contract_terms TEXT NOT NULL DEFAULT '',
    ADD COLUMN invited_by_admin_email VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN invited_at TIMESTAMP NULL,
    ADD COLUMN contract_accepted_at TIMESTAMP NULL;

UPDATE trainer_affiliates
SET contract_accepted_at = enrolled_at
WHERE is_active = TRUE;

ALTER TABLE trainer_affiliates
    ALTER COLUMN contract_terms DROP DEFAULT,
    ALTER COLUMN invited_by_admin_email DROP DEFAULT;
