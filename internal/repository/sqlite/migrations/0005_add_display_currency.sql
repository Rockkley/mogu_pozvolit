-- +goose Up
-- display_currency persists the user's preferred conversion/display currency.
-- Controls which currency prices are shown in the home screen orange block.
-- Defaults to 'RUB' for all existing users.
ALTER TABLE users ADD COLUMN display_currency TEXT NOT NULL DEFAULT 'RUB';

-- +goose Down
ALTER TABLE users DROP COLUMN display_currency;