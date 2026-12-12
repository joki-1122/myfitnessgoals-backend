CREATE TABLE IF NOT EXISTS public.program_assignment_training_maxes (
    id                      uuid        NOT NULL,
    program_assignment_id   uuid        NOT NULL,
    routine_id              uuid        NOT NULL,
    exercise_template_id    uuid        NOT NULL,
    load_in_grams           integer     NOT NULL,
    created_at              timestamptz NOT NULL,
    updated_at              timestamptz NOT NULL,
    PRIMARY KEY (id),
    UNIQUE (program_assignment_id, routine_id, exercise_template_id)
);

CREATE INDEX IF NOT EXISTS idx_program_assignment_training_maxes_assignment
    ON public.program_assignment_training_maxes (program_assignment_id);
