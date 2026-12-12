CREATE TABLE sets (
    id UUID PRIMARY KEY NOT NULL,
    index INT NOT NULL,
    type VARCHAR(20) NOT NULL,

    exercise_id UUID NOT NULL,

    load_in_grams INT,
    reps INT,
    distance_millimeters INT,
    duration_seconds INT,
    rpe INT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,

    CONSTRAINT fk_exercise
        FOREIGN KEY (exercise_id)
        REFERENCES exercises(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
);