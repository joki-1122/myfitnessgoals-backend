UPDATE exercise_templates
SET
    name_en = LEFT(name_en, 50),
    name_hr = LEFT(name_hr, 50)
WHERE LENGTH(name_en) > 50 OR LENGTH(name_hr) > 50;

ALTER TABLE exercise_templates
    ALTER COLUMN name_en TYPE VARCHAR(50),
    ALTER COLUMN name_hr TYPE VARCHAR(50);
