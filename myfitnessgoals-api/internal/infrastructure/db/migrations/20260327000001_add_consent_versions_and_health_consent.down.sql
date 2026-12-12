ALTER TABLE accounts
    DROP COLUMN IF EXISTS health_data_consent_version,
    DROP COLUMN IF EXISTS health_data_consent_at,
    DROP COLUMN IF EXISTS privacy_version,
    DROP COLUMN IF EXISTS terms_version;
