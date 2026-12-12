ALTER TABLE sets
    DROP COLUMN IF EXISTS prescription_target_type,
    DROP COLUMN IF EXISTS prescribed_weight_in_grams,
    DROP COLUMN IF EXISTS prescribed_min_reps,
    DROP COLUMN IF EXISTS prescribed_max_reps;
