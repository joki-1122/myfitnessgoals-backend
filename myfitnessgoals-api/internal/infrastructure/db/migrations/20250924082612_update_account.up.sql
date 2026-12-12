ALTER TABLE accounts
ADD COLUMN stripe_customer_id VARCHAR(50),
ADD COLUMN has_free_access BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX idx_accounts_stripe_customer_id ON accounts(stripe_customer_id);