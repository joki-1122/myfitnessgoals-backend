-- +migrate Up
-- SQL Up Migration for updating exercise_templates with array fields

-- Drop the old columns
ALTER TABLE exercise_templates
  DROP COLUMN IF EXISTS primary_muscle_group,
  DROP COLUMN IF EXISTS secondary_muscle_group,
  DROP COLUMN IF EXISTS equipment;

-- Add the new columns with text[] type
ALTER TABLE exercise_templates
  ADD COLUMN primary_muscle_groups text[] NOT NULL,
  ADD COLUMN secondary_muscle_groups text[] NOT NULL,
  ADD COLUMN equipments text[] NOT NULL;