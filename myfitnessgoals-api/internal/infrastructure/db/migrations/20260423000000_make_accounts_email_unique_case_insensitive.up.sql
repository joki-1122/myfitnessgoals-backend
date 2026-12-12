DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM public.accounts
        GROUP BY LOWER(email)
        HAVING COUNT(*) > 1
    ) THEN
        RAISE EXCEPTION 'Cannot enforce case-insensitive email uniqueness: duplicate normalized emails exist in accounts';
    END IF;
END $$;

DROP INDEX IF EXISTS idx_accounts_email;

CREATE UNIQUE INDEX idx_accounts_email_lower ON public.accounts (LOWER(email));
