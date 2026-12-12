-- Add sync indexes for tables exposed via the UpdatedSince + IsDeleted query
-- pattern in internal/infrastructure/db/query_utils.go.
--
-- The sync query is always:
--   WHERE updated_at > ? AND deleted_at [IS NULL | IS NOT NULL] AND <ownership filter>
--   ORDER BY updated_at ASC LIMIT chunk
--
-- For each sync table, the index must lead with the ownership column(s) so the
-- planner can equality-seek, then range-scan + sort-free on updated_at. All
-- indexes are partial on `deleted_at IS NULL` to keep the hot path slim;
-- sync-of-deleted requests are rare and may fall back to a sequential scan.
--
-- Existing covered tables (no changes needed):
--   - trainers              -> idx_updated_deleted (000001_initial.up.sql:34)
--   - training_contracts    -> idx_(client|trainer)_updated_deleted (000001_initial.up.sql:114-115)

-- exercise_templates (sync: exercise_template_repository.go:52)
CREATE INDEX IF NOT EXISTS idx_exercise_templates_updated
    ON exercise_templates (updated_at)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_exercise_templates_created_by_updated
    ON exercise_templates (created_by, updated_at)
    WHERE deleted_at IS NULL;

-- workouts (sync: workout_repository.go:51)
CREATE INDEX IF NOT EXISTS idx_workouts_user_updated
    ON workouts (user_id, updated_at)
    WHERE deleted_at IS NULL;

-- exercises (sync: exercise_repository.go:50, ownership via parent FK)
CREATE INDEX IF NOT EXISTS idx_exercises_workout_updated
    ON exercises (workout_id, updated_at)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_exercises_routine_updated
    ON exercises (routine_id, updated_at)
    WHERE deleted_at IS NULL;

-- sets (sync: set_repository.go:94, ownership via exercise FK)
CREATE INDEX IF NOT EXISTS idx_sets_exercise_updated
    ON sets (exercise_id, updated_at)
    WHERE deleted_at IS NULL;

-- routines (sync: routine_repository.go:50; filtered by user_id OR created_by)
CREATE INDEX IF NOT EXISTS idx_routines_user_updated
    ON routines (user_id, updated_at)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_routines_created_by_updated
    ON routines (created_by, updated_at)
    WHERE deleted_at IS NULL;

-- clients (sync: client_repository.go:38; JOIN on accounts + training_contracts,
-- the outer sort still benefits from an updated_at index on clients)
CREATE INDEX IF NOT EXISTS idx_clients_updated
    ON clients (updated_at)
    WHERE deleted_at IS NULL;

-- trainer_profiles (sync: portfolio_repository.go:143)
CREATE INDEX IF NOT EXISTS idx_trainer_profiles_updated
    ON trainer_profiles (updated_at)
    WHERE deleted_at IS NULL;

-- chats (sync: chat_repository.go:82; filtered by trainer_id OR client_id)
CREATE INDEX IF NOT EXISTS idx_chats_trainer_updated
    ON chats (trainer_id, updated_at)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_chats_client_updated
    ON chats (client_id, updated_at)
    WHERE deleted_at IS NULL;

-- messages (sync: message_repository.go:71)
CREATE INDEX IF NOT EXISTS idx_messages_chat_updated
    ON messages (chat_id, updated_at)
    WHERE deleted_at IS NULL;
