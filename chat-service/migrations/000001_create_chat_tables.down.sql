DROP INDEX IF EXISTS idx_messages_author;
DROP INDEX IF EXISTS idx_messages_chat_created;
DROP INDEX IF EXISTS idx_chat_participants_user;

ALTER TABLE chat_participants
DROP CONSTRAINT IF EXISTS fk_last_read_message;

DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS chat_participants;
DROP TABLE IF EXISTS chats;
DROP TABLE IF EXISTS users;