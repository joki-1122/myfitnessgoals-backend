-- #355: users can use the app before confirming their email.
-- confirmation_email_sent_at: last time a confirmation email went out (resend throttle).
-- confirmation_reminders_sent: how many reminder emails were sent (day 2, day 7; then stop).
ALTER TABLE public.accounts ADD COLUMN IF NOT EXISTS confirmation_email_sent_at timestamptz;
ALTER TABLE public.accounts ADD COLUMN IF NOT EXISTS confirmation_reminders_sent integer NOT NULL DEFAULT 0;

-- Daily jobs (reminders, cleanup of abandoned unconfirmed accounts) scan only
-- unconfirmed, non-deleted accounts by age.
CREATE INDEX IF NOT EXISTS idx_accounts_unconfirmed_created
    ON public.accounts (created_at)
    WHERE is_email_confirmed = false AND deleted_at IS NULL;
