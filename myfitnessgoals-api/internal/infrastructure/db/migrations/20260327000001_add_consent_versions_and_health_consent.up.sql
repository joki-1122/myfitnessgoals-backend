ALTER TABLE accounts
    ADD COLUMN terms_version VARCHAR(32),
    ADD COLUMN privacy_version VARCHAR(32),
    ADD COLUMN health_data_consent_at TIMESTAMP,
    ADD COLUMN health_data_consent_version VARCHAR(32);

UPDATE accounts
SET
    terms_version = CASE
        WHEN terms_accepted_at IS NOT NULL AND terms_version IS NULL THEN '2026-03-27'
        ELSE terms_version
    END,
    privacy_version = CASE
        WHEN privacy_accepted_at IS NOT NULL AND privacy_version IS NULL THEN '2026-03-27'
        ELSE privacy_version
    END,
    health_data_consent_at = CASE
        WHEN privacy_accepted_at IS NOT NULL AND health_data_consent_at IS NULL THEN privacy_accepted_at
        ELSE health_data_consent_at
    END,
    health_data_consent_version = CASE
        WHEN privacy_accepted_at IS NOT NULL AND health_data_consent_version IS NULL THEN '2026-03-27'
        ELSE health_data_consent_version
    END;
