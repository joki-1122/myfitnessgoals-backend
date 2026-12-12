ALTER TABLE public.program_weeks
    ADD COLUMN load_modifier_percent INT,
    ADD COLUMN is_deload BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE public.scheduled_sessions
    ADD COLUMN load_modifier_percent INT,
    ADD COLUMN is_deload BOOLEAN NOT NULL DEFAULT false;
