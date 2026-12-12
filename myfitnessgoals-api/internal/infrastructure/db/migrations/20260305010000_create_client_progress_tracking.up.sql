CREATE TABLE IF NOT EXISTS client_body_measurements (
    id UUID PRIMARY KEY,
    client_id UUID NOT NULL REFERENCES clients(id),
    recorded_by_trainer UUID NOT NULL REFERENCES trainers(id),
    recorded_at TIMESTAMP NOT NULL,
    weight_in_grams BIGINT,
    waist_millimeters INTEGER,
    hip_millimeters INTEGER,
    body_fat_percent DOUBLE PRECISION,
    notes VARCHAR(500),
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_body_measurements_client_recorded
    ON client_body_measurements(client_id, recorded_at DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS client_readiness_entries (
    id UUID PRIMARY KEY,
    client_id UUID NOT NULL REFERENCES clients(id),
    recorded_by_trainer UUID NOT NULL REFERENCES trainers(id),
    sleep_quality INTEGER NOT NULL,
    soreness_level INTEGER NOT NULL,
    stress_level INTEGER NOT NULL,
    energy_level INTEGER NOT NULL,
    notes VARCHAR(500),
    recorded_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    CHECK (sleep_quality BETWEEN 1 AND 5),
    CHECK (soreness_level BETWEEN 1 AND 5),
    CHECK (stress_level BETWEEN 1 AND 5),
    CHECK (energy_level BETWEEN 1 AND 5)
);

CREATE INDEX IF NOT EXISTS idx_readiness_client_recorded
    ON client_readiness_entries(client_id, recorded_at DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS client_goal_phases (
    id UUID PRIMARY KEY,
    client_id UUID NOT NULL REFERENCES clients(id),
    created_by_trainer UUID NOT NULL REFERENCES trainers(id),
    phase VARCHAR(32) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    notes VARCHAR(500),
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP,
    CHECK (phase IN ('fat_loss', 'hypertrophy', 'strength', 'conditioning')),
    CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX IF NOT EXISTS idx_goal_phase_client_start
    ON client_goal_phases(client_id, start_date DESC)
    WHERE deleted_at IS NULL;
