-- +goose Up

ALTER TABLE users ADD COLUMN created_at   INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN last_seen_at INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE users DROP COLUMN last_seen_at;
ALTER TABLE users DROP COLUMN created_at;
