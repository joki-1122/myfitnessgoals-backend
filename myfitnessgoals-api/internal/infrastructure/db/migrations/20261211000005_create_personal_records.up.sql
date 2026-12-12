-- Personal records: an append-only log of "this set beat your previous best"
-- events. Never updated after insert; the current record for a given
-- (user, exercise, type) is whichever row has the greatest value.

CREATE TABLE IF NOT EXISTS public.personal_records (
    id                      uuid        NOT NULL,
    user_id                 uuid        NOT NULL,
    exercise_template_id    uuid        NOT NULL,
    record_type             varchar(30) NOT NULL,
    load_in_grams           integer,
    reps                    integer,
    duration_seconds        integer,
    distance_millimeters    integer,
    workout_id              uuid        NOT NULL,
    set_id                  uuid,
    achieved_at             timestamptz NOT NULL,
    created_at              timestamptz NOT NULL,
    updated_at              timestamptz NOT NULL,
    deleted_at              timestamptz,
    PRIMARY KEY (id)
);

CREATE INDEX IF NOT EXISTS idx_personal_records_user_exercise_type
    ON public.personal_records (user_id, exercise_template_id, record_type);

-- Keyset sync index: (ownership, updated_at, id) partial on non-deleted, so a
-- page boundary never skips a row sharing updated_at with its neighbor.
CREATE INDEX IF NOT EXISTS idx_personal_records_user_updated
    ON public.personal_records (user_id, updated_at, id) WHERE deleted_at IS NULL;
