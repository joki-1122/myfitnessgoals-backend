-- Back to the pre-#392 behaviour: an accepted renewal is active at once and
-- the contract it continues is completed.
BEGIN;

UPDATE public.training_contracts AS prev
SET contract_status = 'completed', updated_at = NOW()
FROM public.training_contracts AS renewal
WHERE renewal.renewed_from_id = prev.id
  AND renewal.contract_status = 'scheduled'
  AND renewal.deleted_at IS NULL
  AND prev.contract_status = 'active';

UPDATE public.training_contracts
SET contract_status = 'active', updated_at = NOW()
WHERE contract_status = 'scheduled';

DROP INDEX IF EXISTS public.uq_training_contracts_open_renewal;
CREATE UNIQUE INDEX IF NOT EXISTS uq_training_contracts_pending_renewal
    ON public.training_contracts (renewed_from_id)
    WHERE renewed_from_id IS NOT NULL AND contract_status = 'pending' AND deleted_at IS NULL;

COMMIT;
