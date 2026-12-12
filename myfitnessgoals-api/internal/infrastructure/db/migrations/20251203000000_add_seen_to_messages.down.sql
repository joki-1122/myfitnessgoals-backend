-- Drop index
DROP INDEX IF EXISTS idx_messages_seen;

-- Remove seen column from messages table
ALTER TABLE messages
DROP COLUMN IF EXISTS seen;
