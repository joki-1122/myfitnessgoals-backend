-- +migrate Up
-- Migrate legacy equipment values to the new taxonomy.
--
-- Old → New mapping:
--   dumbbells  → dumbbell   (rename to singular)
--   bodyweight → none       (no equipment needed)
--   pull-up_bar → other     (no direct equivalent)
--   bench      → other      (no direct equivalent)
--   cable      → machine    (cable machines are machines)
--   trx        → suspension (TRX is a suspension trainer)

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'dumbbells', 'dumbbell')
WHERE 'dumbbells' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'bodyweight', 'none')
WHERE 'bodyweight' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'pull-up_bar', 'other')
WHERE 'pull-up_bar' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'bench', 'other')
WHERE 'bench' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'cable', 'machine')
WHERE 'cable' = ANY(equipments);

UPDATE exercise_templates
SET equipments = array_replace(equipments, 'trx', 'suspension')
WHERE 'trx' = ANY(equipments);
