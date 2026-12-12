-- +migrate Down
-- Revert to non-deferrable constraint
ALTER TABLE message_assets DROP CONSTRAINT fk_message;
ALTER TABLE message_assets ADD CONSTRAINT fk_message
    FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE;
