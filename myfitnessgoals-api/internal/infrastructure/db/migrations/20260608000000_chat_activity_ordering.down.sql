DROP TRIGGER IF EXISTS bump_chat_updated_at_on_message_trigger ON messages;
DROP FUNCTION IF EXISTS bump_chat_updated_at_on_message();

-- The updated_at backfill is not reverted: it carries no semantic loss and the
-- prior values (chat creation time) are not recoverable.
