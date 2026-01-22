-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
CREATE TABLE chats (
                       id SERIAL PRIMARY KEY,
                       title TEXT NOT NULL CHECK (LENGTH(TRIM(title)) > 0 AND LENGTH(TRIM(title)) <= 200),
                       created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE messages (
                          id SERIAL PRIMARY KEY,
                          chat_id INTEGER NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
                          text TEXT NOT NULL CHECK (LENGTH(TRIM(text)) > 0 AND LENGTH(TRIM(text)) <= 5000),
                          created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS chats;