-- Add consent timestamp columns to accounts table
ALTER TABLE accounts ADD COLUMN terms_accepted_at TIMESTAMP;
ALTER TABLE accounts ADD COLUMN privacy_accepted_at TIMESTAMP;
