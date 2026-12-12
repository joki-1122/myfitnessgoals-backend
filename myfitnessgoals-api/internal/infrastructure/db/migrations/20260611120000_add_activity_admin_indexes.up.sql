-- Admin activity tracing read path (#289): a global, filterable, paginated view
-- over activity_logs ordered newest-first. The existing
-- idx_activity_logs_subject_created already serves "filter by affected user"
-- (subject_user_id leading) + ordering. These two add the remaining access paths:
--
--   * idx_activity_logs_created       — the unfiltered admin list and any
--                                       low-cardinality filter (action /
--                                       resource_type), which ride the
--                                       created_at ordering with a residual
--                                       predicate.
--   * idx_activity_logs_actor_created — "filter by initiator" + ordering.
CREATE INDEX IF NOT EXISTS idx_activity_logs_created
    ON public.activity_logs (created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_activity_logs_actor_created
    ON public.activity_logs (actor_id, created_at DESC, id DESC);
