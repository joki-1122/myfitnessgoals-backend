DROP INDEX IF EXISTS public.uq_training_contracts_pending_renewal;
DROP INDEX IF EXISTS public.idx_training_contracts_renewed_from;
ALTER TABLE public.training_contracts DROP COLUMN IF EXISTS renewed_from_id;
