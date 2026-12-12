-- Programs: trainer-authored blueprints made of an ordered set of routines plus a
-- default block duration. A program is assigned to a client as a private copy.
-- Additive + nullable only; existing routines are unaffected (program_id IS NULL).

CREATE TABLE IF NOT EXISTS public.programs (
    id             uuid        NOT NULL,
    title          varchar(50) NOT NULL,
    user_id        uuid,
    created_by     uuid        NOT NULL,
    duration_weeks integer     NOT NULL,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,
    deleted_at     timestamptz,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_programs_created_by ON public.programs (created_by);
CREATE INDEX IF NOT EXISTS idx_programs_user_id ON public.programs (user_id);

-- Ordered membership of routines within a program.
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

-- Discriminator on the existing routines table: set when a routine is a private
-- program-member copy. Standalone routines keep program_id NULL and are unaffected.
ALTER TABLE public.routines ADD COLUMN IF NOT EXISTS program_id uuid;
CREATE INDEX IF NOT EXISTS idx_routines_program_id ON public.routines (program_id);
