ALTER TABLE accounts
ADD COLUMN country VARCHAR(2) NOT NULL DEFAULT 'HR';

CREATE INDEX idx_accounts_country ON accounts(country);
