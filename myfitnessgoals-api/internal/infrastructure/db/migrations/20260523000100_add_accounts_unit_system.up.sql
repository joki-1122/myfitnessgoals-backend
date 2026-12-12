-- Add unit_system preference column to accounts table.
-- Values: 'metric' (default) or 'imperial'. Used for client-side rendering only;
-- measurements continue to be stored and transmitted in canonical units.
ALTER TABLE accounts ADD COLUMN unit_system VARCHAR(10) DEFAULT 'metric' NOT NULL;
