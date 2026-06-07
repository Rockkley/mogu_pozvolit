-- +goose Up
-- Exchange rates are stored per base currency so the app can calculate prices
-- from the database even when the external FX API is unavailable.
CREATE TABLE IF NOT EXISTS fx_rates
(
    base_currency   TEXT    NOT NULL,
    target_currency TEXT    NOT NULL,
    rate            REAL    NOT NULL CHECK (rate > 0),
    updated_at      INTEGER NOT NULL,

    PRIMARY KEY (base_currency, target_currency)
);

CREATE INDEX idx_fx_rates_base_updated_at ON fx_rates (base_currency, updated_at);

-- +goose Down
DROP INDEX idx_fx_rates_base_updated_at;
DROP TABLE fx_rates;
