-- +goose Up

ALTER TABLE items ADD COLUMN source TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE items DROP COLUMN source;

