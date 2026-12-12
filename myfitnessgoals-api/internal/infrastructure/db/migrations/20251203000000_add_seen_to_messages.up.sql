-- Add seen column to messages table
ALTER TABLE messages
ADD COLUMN seen BOOLEAN NOT NULL DEFAULT false;

-- Create index on seen column for faster queries (e.g., get unread messages)
CREATE INDEX idx_messages_seen ON messages(receiver_id, seen) WHERE seen = false;

-- Add comment
COMMENT ON COLUMN messages.seen IS 'Indicates whether the message has been seen by the receiver';
