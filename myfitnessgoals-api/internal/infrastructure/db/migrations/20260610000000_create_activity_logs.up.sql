-- Activity log: append-only trail of create/edit/delete actions on client
-- training data (workouts, routines, exercises, sets). Web read path only — this
-- table is NOT part of the mobile UpdatedSince sync, so it has no updated_at /
-- deleted_at and no sync-covering index.

CREATE TABLE IF NOT EXISTS public.activity_logs (
    id              uuid        NOT NULL,
    subject_user_id uuid        NOT NULL,
    actor_id        uuid        NOT NULL,
    actor_type      varchar(20) NOT NULL,
    action          varchar(20) NOT NULL,
    resource_type   varchar(20) NOT NULL,
    resource_id     uuid        NOT NULL,
    summary         varchar(255),
    created_at      timestamptz NOT NULL,
    PRIMARY KEY (id)
);

-- Supports the per-client keyset query:
--   WHERE subject_user_id = ? AND (created_at, id) < (?, ?)
--   ORDER BY created_at DESC, id DESC
CREATE INDEX IF NOT EXISTS idx_activity_logs_subject_created
    ON public.activity_logs (subject_user_id, created_at DESC, id DESC);
