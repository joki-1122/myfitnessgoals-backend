ALTER TABLE accounts
DROP COLUMN IF EXISTS stripe_customer_id,
DROP COLUMN IF EXISTS has_free_access;
