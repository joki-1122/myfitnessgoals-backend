-- Program assignments: links a client to their private copy of a program.
-- Synced per-client (calendar) and per-trainer (adherence), so the keyset sync
-- indexes are created here with the table. Scheduling columns (start date, weekdays,
-- timezone) are added in the day-selection/generation migration.

CREATE TABLE IF NOT EXISTS public.program_assignments (
    id         uuid        NOT NULL,
    program_id uuid        NOT NULL,
    client_id  uuid        NOT NULL,
    trainer_id uuid        NOT NULL,
    status     varchar(20) NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    deleted_at timestamptz,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_program_assignments_program_id ON public.program_assignments (program_id);

-- Keyset sync indexes: (ownership, updated_at, id) partial on non-deleted, so a
-- batch-generated block never skips rows at a pagination boundary.
CREATE INDEX IF NOT EXISTS idx_program_assignments_client_updated
    ON public.program_assignments (client_id, updated_at, id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_program_assignments_trainer_updated
    ON public.program_assignments (trainer_id, updated_at, id) WHERE deleted_at IS NULL;
