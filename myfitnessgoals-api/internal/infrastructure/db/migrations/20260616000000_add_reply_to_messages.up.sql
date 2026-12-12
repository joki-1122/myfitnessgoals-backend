-- #307: a message can reply to an earlier message in the same chat (quoted
-- reply). If the original row is ever removed, the reply stays and just loses
-- the link.
ALTER TABLE messages
    ADD COLUMN reply_to_message_id UUID NULL REFERENCES messages(id) ON DELETE SET NULL;

-- Keeps ON DELETE SET NULL cheap; only replies have a value.
CREATE INDEX idx_messages_reply_to ON messages (reply_to_message_id) WHERE reply_to_message_id IS NOT NULL;
