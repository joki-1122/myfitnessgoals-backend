-- +migrate Up
CREATE TABLE exercises (
    id UUID PRIMARY KEY NOT NULL,
    index INT NOT NULL,
    title VARCHAR(50) NOT NULL,
    notes VARCHAR(500),
    rest_seconds INT,

    routine_id UUID,
    workout_id UUID,
    exercise_template_id UUID NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,

    CONSTRAINT fk_routine
        FOREIGN KEY (routine_id) 
        REFERENCES routines(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    CONSTRAINT fk_workout
        FOREIGN KEY (workout_id)
        REFERENCES workouts(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,

    CONSTRAINT fk_exercise_template
        FOREIGN KEY (exercise_template_id) 
        REFERENCES exercise_templates(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
);
