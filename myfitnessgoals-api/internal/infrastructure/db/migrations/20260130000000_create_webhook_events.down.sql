-- +migrate Down
-- Drop webhook_events table

DROP TABLE IF EXISTS payment.webhook_events;
