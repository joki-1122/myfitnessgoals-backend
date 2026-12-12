-- Scheduling: add the client's day-selection columns to program_assignments and
-- create the dated calendar entries. Additive + nullable; existing rows unaffected.

ALTER TABLE public.program_assignments ADD COLUMN IF NOT EXISTS start_date date;
ALTER TABLE public.program_assignments ADD COLUMN IF NOT EXISTS selected_weekdays integer;
ALTER TABLE public.program_assignments ADD COLUMN IF NOT EXISTS client_timezone varchar(64);

CREATE TABLE IF NOT EXISTS public.scheduled_sessions (
    id                   uuid        NOT NULL,
    assignment_id        uuid        NOT NULL,
    client_id            uuid        NOT NULL,
    trainer_id           uuid        NOT NULL,
    routine_id           uuid        NOT NULL,
    scheduled_date       date        NOT NULL,
    status               varchar(20) NOT NULL,
    completed_workout_id uuid,
    original_date        date,
    created_at           timestamptz NOT NULL,
    updated_at           timestamptz NOT NULL,
    deleted_at           timestamptz,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_scheduled_sessions_assignment_id ON public.scheduled_sessions (assignment_id);

-- Keyset sync indexes: (ownership, updated_at, id) partial on non-deleted, so a
-- batch-generated block never skips rows at a pagination boundary.
CREATE INDEX IF NOT EXISTS idx_scheduled_sessions_client_updated
    ON public.scheduled_sessions (client_id, updated_at, id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_scheduled_sessions_trainer_updated
    ON public.scheduled_sessions (trainer_id, updated_at, id) WHERE deleted_at IS NULL;
