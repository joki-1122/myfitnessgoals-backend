-- +migrate Up
-- Make the message_assets FK constraint DEFERRABLE to allow inserting assets before message
-- This fixes the SSE race condition where the trigger fires before assets are committed
ALTER TABLE message_assets DROP CONSTRAINT fk_message;
ALTER TABLE message_assets ADD CONSTRAINT fk_message
    FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE
    DEFERRABLE INITIALLY IMMEDIATE;
