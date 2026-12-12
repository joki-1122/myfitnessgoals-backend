-- Drop sync indexes added in 20260519000000_add_sync_indexes.up.sql

DROP INDEX IF EXISTS idx_exercise_templates_updated;
DROP INDEX IF EXISTS idx_exercise_templates_created_by_updated;

DROP INDEX IF EXISTS idx_workouts_user_updated;

DROP INDEX IF EXISTS idx_exercises_workout_updated;
DROP INDEX IF EXISTS idx_exercises_routine_updated;

DROP INDEX IF EXISTS idx_sets_exercise_updated;

DROP INDEX IF EXISTS idx_routines_user_updated;
DROP INDEX IF EXISTS idx_routines_created_by_updated;

DROP INDEX IF EXISTS idx_clients_updated;

DROP INDEX IF EXISTS idx_trainer_profiles_updated;

DROP INDEX IF EXISTS idx_chats_trainer_updated;
DROP INDEX IF EXISTS idx_chats_client_updated;

DROP INDEX IF EXISTS idx_messages_chat_updated;
