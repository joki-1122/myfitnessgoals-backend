DROP INDEX IF EXISTS idx_trainer_affiliates_status;

ALTER TABLE trainer_affiliates
    DROP CONSTRAINT IF EXISTS trainer_affiliates_commission_percentage_check,
    DROP CONSTRAINT IF EXISTS trainer_affiliates_status_check,
    DROP COLUMN IF EXISTS rejected_at,
    DROP COLUMN IF EXISTS commission_percentage,
    DROP COLUMN IF EXISTS status;
