-- Remove optimized partial indexes
DROP INDEX IF EXISTS idx_exercises_workout_id_active;
DROP INDEX IF EXISTS idx_exercises_routine_id_active;
DROP INDEX IF EXISTS idx_sets_exercise_id_active;
DROP INDEX IF EXISTS idx_exercises_template_id_active;
