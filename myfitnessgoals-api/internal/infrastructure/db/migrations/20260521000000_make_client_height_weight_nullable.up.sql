ALTER TABLE clients
    ALTER COLUMN weight_in_grams DROP NOT NULL,
    ALTER COLUMN height_in_millimeters DROP NOT NULL;

UPDATE clients SET weight_in_grams = NULL WHERE weight_in_grams = 0;
UPDATE clients SET height_in_millimeters = NULL WHERE height_in_millimeters = 0;
