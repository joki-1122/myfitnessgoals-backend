-- +migrate Down
-- Drop trigger and function first

DROP TRIGGER IF EXISTS new_message_trigger ON messages;
DROP FUNCTION IF EXISTS notify_new_message;

-- Then drop tables
DROP TABLE IF EXISTS training_contracts;
DROP TABLE IF EXISTS exercise_templates;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS chats;
DROP TABLE IF EXISTS clients;
DROP TABLE IF EXISTS trainers;
DROP TABLE IF EXISTS accounts;
