-- The daily missed-session alert and the session reminder look up planned
-- sessions by date; without this they walk every planned session.
CREATE INDEX IF NOT EXISTS idx_scheduled_sessions_planned_date
    ON public.scheduled_sessions (scheduled_date)
    WHERE status = 'planned' AND deleted_at IS NULL;
