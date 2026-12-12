-- Supports HasPlannedSessionOnDate's reschedule-conflict check, which filters
-- on assignment_id + scheduled_date + status. The existing single-column
-- assignment_id index forces a heap filter over every session in the block.
CREATE INDEX IF NOT EXISTS idx_scheduled_sessions_assignment_date_status
    ON public.scheduled_sessions (assignment_id, scheduled_date, status)
    WHERE deleted_at IS NULL;
