-- +migrate Down
-- Drop payment schema and tables

DROP TABLE IF EXISTS payment.payments;
DROP TABLE IF EXISTS payment.subscriptions;
DROP SCHEMA IF EXISTS payment CASCADE;