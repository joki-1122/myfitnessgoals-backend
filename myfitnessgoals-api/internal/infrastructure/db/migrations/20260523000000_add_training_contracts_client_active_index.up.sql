-- Partial index for active-contract scans keyed by client. Used by:
--   * AnalyticsRepository.ListActiveContractClientIDsMissingBodyMeasurementSince
--     (the weekly measurement reminder cron, runs Monday 09:00 UTC),
--   * any future per-client active-contract lookup.
--
-- The reminder query is:
--   SELECT DISTINCT tc.client_id
--   FROM training_contracts tc
--   JOIN clients c ON c.id = tc.client_id AND c.deleted_at IS NULL
--   LEFT JOIN client_body_measurements cbm
--     ON cbm.client_id = tc.client_id AND cbm.deleted_at IS NULL
--     AND cbm.recorded_at >= ?
--   WHERE tc.contract_status = 'active'
--     AND tc.deleted_at IS NULL
--     AND tc.start_date <= ?
--     AND cbm.id IS NULL
--
-- The existing idx_client_updated_deleted (000001_initial.up.sql:114) leads
-- with (client_id, updated_at, deleted_at) -- usable but suboptimal since
-- updated_at is the second key, forcing the planner to filter contract_status
-- during the scan. This partial index targets the predicate exactly so the
-- planner can index-seek on client_id with both filters pre-applied.
CREATE INDEX idx_training_contracts_client_active
    ON public.training_contracts (client_id)
    WHERE contract_status = 'active' AND deleted_at IS NULL;
