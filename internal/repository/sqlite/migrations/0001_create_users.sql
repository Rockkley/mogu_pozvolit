-- +goose Up
CREATE TABLE IF NOT EXISTS users
(
    id                  TEXT PRIMARY KEY NOT NULL,
    nickname            TEXT             NOT NULL,
    email               TEXT             NOT NULL UNIQUE,
    password_hash       TEXT             NOT NULL,
    salary              REAL             NOT NULL DEFAULT 0,
    salary_currency     TEXT             NOT NULL DEFAULT 'RUB',
    favorite_expense_id TEXT,
    active_wish_id      TEXT             REFERENCES items (id) ON DELETE SET NULL,

    FOREIGN KEY (favorite_expense_id)
        REFERENCES items (id)
        ON DELETE SET NULL
);

-- +goose Down
DROP TABLE IF EXISTS users;

