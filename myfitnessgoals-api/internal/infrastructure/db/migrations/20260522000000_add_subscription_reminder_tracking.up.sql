ALTER TABLE payment.subscriptions ADD COLUMN last_reminder_sent_at TIMESTAMPTZ NULL;

CREATE INDEX idx_subscriptions_reminder_lookup
    ON payment.subscriptions (current_period_end)
    WHERE status IN ('active', 'trialing') AND cancel_at_period_end = false;
