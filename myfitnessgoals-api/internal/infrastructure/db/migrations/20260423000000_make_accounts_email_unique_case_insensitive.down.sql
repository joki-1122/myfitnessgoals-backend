DROP INDEX IF EXISTS idx_accounts_email_lower;

CREATE UNIQUE INDEX idx_accounts_email ON public.accounts (email);
