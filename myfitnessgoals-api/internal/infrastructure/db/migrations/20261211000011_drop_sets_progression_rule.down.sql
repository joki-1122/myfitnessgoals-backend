ALTER TABLE sets
    ADD COLUMN prescribed_progression_increment_type VARCHAR(20),
    ADD COLUMN prescribed_progression_increment_value INT,
    ADD COLUMN prescribed_progression_sessions_per_increment INT;
