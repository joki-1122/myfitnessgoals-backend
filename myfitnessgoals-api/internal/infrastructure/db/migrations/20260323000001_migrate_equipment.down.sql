-- +migrate Down
-- Revert equipment values back to legacy values.
--
-- NOTE: The following mappings are lossy and cannot be fully reverted:
--   'other'   ← was either 'pull-up_bar' or 'bench' — both mapped to 'other', origin is lost
--   'machine' ← was either 'cable' or original 'machine' — origin is lost
-- These values are left as-is on rollback.

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'dumbbell', 'dumbbells')
WHERE 'dumbbell' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'none', 'bodyweight')
WHERE 'none' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'suspension', 'trx')
WHERE 'suspension' = ANY(equipments);
