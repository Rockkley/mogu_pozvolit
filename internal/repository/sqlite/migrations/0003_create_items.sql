-- +goose Up
-- item_type хранится как TEXT ('wish' | 'expense').
-- Использование iota int опасно: смена порядка констант тихо портит данные.
-- price — REAL, не INTEGER: дробные цены не обрезаются.
-- currency — обязательна с момента создания, дефолт 'RUB'.
-- created_at — unix timestamp в секундах UTC.
CREATE TABLE items
(
    id           TEXT PRIMARY KEY NOT NULL,
    user_id      TEXT             NOT NULL,
    title        TEXT             NOT NULL,
    price        REAL             NOT NULL,
    currency     TEXT             NOT NULL DEFAULT 'RUB',
    created_at   INTEGER          NOT NULL,
    item_type    TEXT             NOT NULL CHECK (item_type IN ('wish', 'expense')),
    expense_kind TEXT             NOT NULL DEFAULT '',
    category     TEXT             NOT NULL DEFAULT '',
    period_code  TEXT             NOT NULL DEFAULT '',
    period_days  INTEGER,

    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX idx_items_user_type ON items (user_id, item_type);

-- +goose Down
DROP INDEX idx_items_user_type;
DROP TABLE items;

