-- #392: an accepted renewal now waits as 'scheduled' until the contract it
-- continues ends, instead of completing that contract straight away.
BEGIN;

-- One open renewal per contract: pending (waiting for an answer) or
-- scheduled (accepted, waiting to start).
DROP INDEX IF EXISTS public.uq_training_contracts_pending_renewal;
CREATE UNIQUE INDEX IF NOT EXISTS uq_training_contracts_open_renewal
    ON public.training_contracts (renewed_from_id)
    WHERE renewed_from_id IS NOT NULL
      AND contract_status IN ('pending', 'scheduled')
      AND deleted_at IS NULL;

-- Repair renewals accepted before this change: the renewal went active before
-- its start date and completed the running contract early. Reopen that
-- contract, then put the renewal back to scheduled. updated_at moves so
-- mobile sync picks both rows up.
UPDATE public.training_contracts AS prev
SET contract_status = 'active', updated_at = NOW()
FROM public.training_contracts AS renewal
WHERE renewal.renewed_from_id = prev.id
  AND renewal.contract_status = 'active'
  AND renewal.start_date > CURRENT_DATE
  AND renewal.deleted_at IS NULL
  AND prev.contract_status = 'completed'
  AND prev.deleted_at IS NULL;

UPDATE public.training_contracts AS renewal
SET contract_status = 'scheduled', updated_at = NOW()
FROM public.training_contracts AS prev
WHERE renewal.renewed_from_id = prev.id
  AND renewal.contract_status = 'active'
  AND renewal.start_date > CURRENT_DATE
  AND renewal.deleted_at IS NULL
  AND prev.contract_status = 'active'
  AND prev.deleted_at IS NULL;

COMMIT;
