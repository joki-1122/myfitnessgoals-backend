ALTER TABLE public.scheduled_sessions DROP COLUMN IF EXISTS reminder_sent_at;
ALTER TABLE public.scheduled_sessions DROP COLUMN IF EXISTS notes;

ALTER TABLE public.program_assignments DROP COLUMN IF EXISTS weekday_overrides;
ALTER TABLE public.program_assignments ADD COLUMN IF NOT EXISTS selected_weekdays integer;
