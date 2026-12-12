-- Index to speed up GetLastSucceededByUserIDs batch query (GROUP BY user_id WHERE status='succeeded')
CREATE INDEX IF NOT EXISTS idx_payments_user_status_created
    ON payment.payments (user_id, status, created_at DESC);

-- Partial index to speed up subscription filter subqueries (EXISTS active/trialing)
CREATE INDEX IF NOT EXISTS idx_subscriptions_user_active
    ON payment.subscriptions (user_id)
    WHERE status IN ('active', 'trialing');
