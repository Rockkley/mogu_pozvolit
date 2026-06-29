-- +goose Up
ALTER TABLE users ADD COLUMN telegram_id       INTEGER;
ALTER TABLE users ADD COLUMN telegram_username TEXT NOT NULL DEFAULT '';

-- Partial index: uniqueness enforced only for non-NULL values,
-- so multiple users without Telegram don't conflict.
CREATE UNIQUE INDEX idx_users_telegram_id ON users(telegram_id)
    WHERE telegram_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_users_telegram_id;
ALTER TABLE users DROP COLUMN telegram_username;
ALTER TABLE users DROP COLUMN telegram_id;