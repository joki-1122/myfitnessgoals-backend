-- +migrate Up
-- Create webhook_events table for idempotency tracking

CREATE TABLE payment.webhook_events (
    id VARCHAR(100) PRIMARY KEY,  -- Stripe event ID (e.g., "evt_1234...")
    type VARCHAR(100) NOT NULL,   -- Event type (e.g., "checkout.session.completed")
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for cleanup queries (delete old events)
CREATE INDEX idx_webhook_events_processed_at ON payment.webhook_events (processed_at);

COMMENT ON TABLE payment.webhook_events IS 'Tracks processed Stripe webhook events for idempotency';
