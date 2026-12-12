UPDATE trainer_invites SET contract_months = 1 WHERE contract_months = 0;
ALTER TABLE trainer_invites DROP CONSTRAINT IF EXISTS trainer_invites_contract_months_check;
ALTER TABLE trainer_invites ADD CONSTRAINT trainer_invites_contract_months_check CHECK (contract_months BETWEEN 1 AND 12);
