-- Add optimized partial indexes for foreign key lookups with soft-delete filter
-- These indexes improve performance when fetching exercises and sets for active (non-deleted) records

-- Index for fetching exercises by workout_id (only active records)
CREATE INDEX IF NOT EXISTS idx_exercises_workout_id_active
    ON exercises(workout_id)
    WHERE deleted_at IS NULL;

-- Index for fetching exercises by routine_id (only active records)
CREATE INDEX IF NOT EXISTS idx_exercises_routine_id_active
    ON exercises(routine_id)
    WHERE deleted_at IS NULL;

-- Index for fetching sets by exercise_id (only active records)
CREATE INDEX IF NOT EXISTS idx_sets_exercise_id_active
    ON sets(exercise_id)
    WHERE deleted_at IS NULL;

-- Index for fetching exercises by exercise_template_id (only active records)
CREATE INDEX IF NOT EXISTS idx_exercises_template_id_active
    ON exercises(exercise_template_id)
    WHERE deleted_at IS NULL;
