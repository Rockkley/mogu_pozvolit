-- +goose Up
-- cushion stores the user's safety buffer amount.
-- Defaults to 0 (not set). Controls the savings coefficient k
-- used in the savings forecast badge on the home screen.
ALTER TABLE users ADD COLUMN cushion          REAL NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN cushion_currency TEXT NOT NULL DEFAULT 'RUB';

-- +goose Down
ALTER TABLE users DROP COLUMN cushion;
ALTER TABLE users DROP COLUMN cushion_currency;