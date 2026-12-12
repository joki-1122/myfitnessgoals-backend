DROP TABLE IF EXISTS public.program_days;
DROP TABLE IF EXISTS public.program_weeks;
ALTER TABLE public.programs DROP COLUMN IF EXISTS description;

CREATE TABLE IF NOT EXISTS public.program_routines (
    id          uuid        NOT NULL,
    program_id  uuid        NOT NULL,
    routine_id  uuid        NOT NULL,
    order_index integer     NOT NULL,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    deleted_at  timestamptz,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_program_routines_program_id ON public.program_routines (program_id);
CREATE INDEX IF NOT EXISTS idx_program_routines_routine_id ON public.program_routines (routine_id);
