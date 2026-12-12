-- #381: contract_months = 0 means contracts created from the invite are
-- ongoing (no end date). The default stays 1 month for now.
ALTER TABLE trainer_invites DROP CONSTRAINT IF EXISTS trainer_invites_contract_months_check;
ALTER TABLE trainer_invites ADD CONSTRAINT trainer_invites_contract_months_check CHECK (contract_months BETWEEN 0 AND 12);
