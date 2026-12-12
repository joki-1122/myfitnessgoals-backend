-- Partial index for active-contract count queries per trainer. Used by:
--   * TrainingContractService.enforceTrainerClientLimit on every trainer-side
--     contract acceptance
--   * SubscriptionService.GetTrainerClientLimit, hit on every mobile dashboard
--     load
--
-- The CountActiveByTrainerID query is:
--   SELECT count(*) FROM training_contracts
--   WHERE trainer_id = ? AND contract_status = 'active' AND deleted_at IS NULL
--
-- The existing idx_trainer_updated_deleted (000001_initial.up.sql:115) leads
-- with (trainer_id, updated_at, deleted_at) -- usable but suboptimal because
-- updated_at is the second key, so the planner still scans many index entries
-- per trainer to filter on contract_status. This partial index targets the
-- count predicate exactly: leftmost trainer_id seek, partial body filters
-- contract_status + deleted_at at index-build time, so the count is a single
-- bitmap-only scan over O(active per trainer) entries.
CREATE INDEX idx_training_contracts_trainer_active
    ON public.training_contracts (trainer_id)
    WHERE contract_status = 'active' AND deleted_at IS NULL;
