DROP INDEX IF EXISTS payment.idx_subscriptions_reminder_lookup;

ALTER TABLE payment.subscriptions DROP COLUMN IF EXISTS last_reminder_sent_at;
