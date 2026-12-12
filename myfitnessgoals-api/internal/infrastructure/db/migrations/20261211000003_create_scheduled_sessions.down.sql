DROP INDEX IF EXISTS idx_scheduled_sessions_trainer_updated;
DROP INDEX IF EXISTS idx_scheduled_sessions_client_updated;
DROP INDEX IF EXISTS idx_scheduled_sessions_assignment_id;
DROP TABLE IF EXISTS public.scheduled_sessions;

ALTER TABLE public.program_assignments DROP COLUMN IF EXISTS client_timezone;
ALTER TABLE public.program_assignments DROP COLUMN IF EXISTS selected_weekdays;
ALTER TABLE public.program_assignments DROP COLUMN IF EXISTS start_date;
