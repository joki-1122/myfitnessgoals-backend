DROP INDEX IF EXISTS public.idx_accounts_unconfirmed_created;
ALTER TABLE public.accounts DROP COLUMN IF EXISTS confirmation_reminders_sent;
ALTER TABLE public.accounts DROP COLUMN IF EXISTS confirmation_email_sent_at;
