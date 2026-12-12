ALTER TABLE sets
    DROP COLUMN IF EXISTS prescribed_progression_increment_type,
    DROP COLUMN IF EXISTS prescribed_progression_increment_value,
    DROP COLUMN IF EXISTS prescribed_progression_sessions_per_increment;
