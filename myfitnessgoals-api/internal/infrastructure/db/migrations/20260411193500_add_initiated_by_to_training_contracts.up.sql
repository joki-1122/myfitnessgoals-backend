ALTER TABLE training_contracts ADD COLUMN initiated_by VARCHAR(20) NOT NULL DEFAULT 'client';
ALTER TABLE training_contracts ALTER COLUMN initiated_by DROP DEFAULT;
