ALTER TABLE public.scheduled_sessions
    DROP COLUMN IF EXISTS load_modifier_percent,
    DROP COLUMN IF EXISTS is_deload;

ALTER TABLE public.program_weeks
    DROP COLUMN IF EXISTS load_modifier_percent,
    DROP COLUMN IF EXISTS is_deload;
