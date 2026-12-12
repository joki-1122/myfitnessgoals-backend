ALTER TABLE workouts
    ADD COLUMN routine_id UUID,
    ADD CONSTRAINT fk_workouts_routine
        FOREIGN KEY (routine_id)
        REFERENCES routines(id);

CREATE INDEX IF NOT EXISTS idx_workouts_routine_id ON workouts(routine_id);
