UPDATE clients SET weight_in_grams = 0 WHERE weight_in_grams IS NULL;
UPDATE clients SET height_in_millimeters = 0 WHERE height_in_millimeters IS NULL;

ALTER TABLE clients
    ALTER COLUMN weight_in_grams SET NOT NULL,
    ALTER COLUMN height_in_millimeters SET NOT NULL;
