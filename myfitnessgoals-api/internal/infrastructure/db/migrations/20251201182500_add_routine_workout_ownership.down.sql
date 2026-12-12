DROP INDEX IF EXISTS idx_workouts_user_id;
DROP INDEX IF EXISTS idx_routines_created_by;
DROP INDEX IF EXISTS idx_routines_user_id;

ALTER TABLE workouts
DROP COLUMN IF EXISTS user_id;

ALTER TABLE routines
DROP COLUMN IF EXISTS created_by,
DROP COLUMN IF EXISTS user_id;
