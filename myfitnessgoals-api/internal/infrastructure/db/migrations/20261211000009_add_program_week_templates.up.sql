-- Program week templates: a program becomes one or more repeating week
-- templates (each a weekday -> routine/rest map) instead of a flat ordered
-- routine list, plus an optional description. Rest days are implicit (no
-- row); a day only needs a row to specify a routine or to carry a note.
-- Replaces program_routines; no data migration since this feature has not
-- shipped to production (epic/scheduled-programs is unmerged).

ALTER TABLE public.programs ADD COLUMN IF NOT EXISTS description varchar(500);

CREATE TABLE IF NOT EXISTS public.program_weeks (
    id          uuid        NOT NULL,
    program_id  uuid        NOT NULL,
    week_index  integer     NOT NULL,
    label       varchar(100),
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    deleted_at  timestamptz,
    PRIMARY KEY (id),
    UNIQUE (program_id, week_index)
);

CREATE INDEX IF NOT EXISTS idx_program_weeks_program_id ON public.program_weeks (program_id);

CREATE TABLE IF NOT EXISTS public.program_days (
    id              uuid        NOT NULL,
    program_week_id uuid        NOT NULL,
    weekday         smallint    NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    slot_type       varchar(10) NOT NULL,
    routine_id      uuid,
    notes           varchar(500),
    created_at      timestamptz NOT NULL,
    updated_at      timestamptz NOT NULL,
    deleted_at      timestamptz,
    PRIMARY KEY (id),
    UNIQUE (program_week_id, weekday)
);

CREATE INDEX IF NOT EXISTS idx_program_days_program_week_id ON public.program_days (program_week_id);
CREATE INDEX IF NOT EXISTS idx_program_days_routine_id ON public.program_days (routine_id);

DROP TABLE IF EXISTS public.program_routines;
