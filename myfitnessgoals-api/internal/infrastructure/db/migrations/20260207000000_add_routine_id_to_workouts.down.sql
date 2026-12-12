DROP INDEX IF EXISTS idx_workouts_routine_id;

ALTER TABLE workouts
    DROP CONSTRAINT IF EXISTS fk_workouts_routine,
    DROP COLUMN IF EXISTS routine_id;
