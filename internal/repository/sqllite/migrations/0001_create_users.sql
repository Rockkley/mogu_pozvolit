-- +goose Up
CREATE TABLE IF NOT EXISTS users
(
    id            TEXT PRIMARY KEY NOT NULL,
    first_name    TEXT             NOT NULL,
    second_name   TEXT             NOT NULL,
    email         TEXT             NOT NULL UNIQUE,
    password_hash TEXT             NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS users;