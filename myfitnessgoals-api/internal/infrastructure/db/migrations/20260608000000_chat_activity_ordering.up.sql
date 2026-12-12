-- Make chats.updated_at reflect last conversation activity so the web chat list
-- can keyset-paginate by activity using the existing
-- (trainer_id, updated_at) / (client_id, updated_at) indexes.

-- Backfill: pull each chat's updated_at up to its most recent message time so
-- existing conversations sort by activity immediately after deploy.
UPDATE chats c
SET updated_at = m.last_at
FROM (
    SELECT chat_id, MAX(created_at) AS last_at
    FROM messages
    GROUP BY chat_id
) m
WHERE c.id = m.chat_id
  AND m.last_at > c.updated_at;

-- Keep chats.updated_at current on every new message, atomically with the insert
-- and across all send paths. Guarded so out-of-order inserts never move it back.
CREATE OR REPLACE FUNCTION bump_chat_updated_at_on_message() RETURNS TRIGGER AS $$
BEGIN
    UPDATE chats
    SET updated_at = NEW.created_at
    WHERE id = NEW.chat_id
      AND updated_at < NEW.created_at;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER bump_chat_updated_at_on_message_trigger
AFTER INSERT ON messages
FOR EACH ROW
EXECUTE FUNCTION bump_chat_updated_at_on_message();
