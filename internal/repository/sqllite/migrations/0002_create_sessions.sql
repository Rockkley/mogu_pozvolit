-- +goose Up
-- token_hash stores SHA-256(raw_token) — the raw bearer token is never persisted.
-- ON DELETE CASCADE removes sessions automatically when the user is deleted.
CREATE TABLE IF NOT EXISTS sessions
(
    token_hash TEXT PRIMARY KEY NOT NULL,
    user_id    TEXT             NOT NULL,
    expires_at INTEGER          NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions (user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_sessions_user_id;
DROP TABLE IF EXISTS sessions;