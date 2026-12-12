-- Add device_language column to accounts table
ALTER TABLE accounts ADD COLUMN device_language VARCHAR(2) DEFAULT 'en' NOT NULL;
