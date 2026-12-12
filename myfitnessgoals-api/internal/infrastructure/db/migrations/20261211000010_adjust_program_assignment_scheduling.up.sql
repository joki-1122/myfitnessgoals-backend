-- Drop the client weekday-picker (the program's week templates now supply
-- training days) and add the client's standing per-weekday override, plus
-- scheduled-session coaching notes and reminder-sent tracking.

ALTER TABLE public.program_assignments DROP COLUMN IF EXISTS selected_weekdays;
ALTER TABLE public.program_assignments ADD COLUMN IF NOT EXISTS weekday_overrides jsonb;

ALTER TABLE public.scheduled_sessions ADD COLUMN IF NOT EXISTS notes varchar(500);
ALTER TABLE public.scheduled_sessions ADD COLUMN IF NOT EXISTS reminder_sent_at timestamptz;
