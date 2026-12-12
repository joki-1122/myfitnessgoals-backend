ALTER TABLE sets
    ADD COLUMN prescription_target_type VARCHAR(20),
    ADD COLUMN prescribed_weight_in_grams INT,
    ADD COLUMN prescribed_min_reps INT,
    ADD COLUMN prescribed_max_reps INT;
