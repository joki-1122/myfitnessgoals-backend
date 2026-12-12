-- Contract renewal (#359): a renewal request is a new pending contract that
-- points at the active contract it continues. Accepting it completes the old
-- contract, so a pair never has two active contracts at once.
ALTER TABLE public.training_contracts
    ADD COLUMN IF NOT EXISTS renewed_from_id uuid REFERENCES public.training_contracts(id);

CREATE INDEX IF NOT EXISTS idx_training_contracts_renewed_from
    ON public.training_contracts (renewed_from_id)
    WHERE renewed_from_id IS NOT NULL AND deleted_at IS NULL;

-- At most one pending renewal per contract, even when both parties (or a
-- double-submit) request one at the same moment.
CREATE UNIQUE INDEX IF NOT EXISTS uq_training_contracts_pending_renewal
    ON public.training_contracts (renewed_from_id)
    WHERE renewed_from_id IS NOT NULL AND contract_status = 'pending' AND deleted_at IS NULL;
