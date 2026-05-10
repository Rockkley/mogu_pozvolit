package sqllite

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma foreign_keys: %w", err)
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY NOT NULL,
			first_name TEXT NOT NULL,
			second_name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL
		)
	`); err != nil {
		return err
	}

	itemsExists, err := tableExists(db, "items")
	if err != nil {
		return err
	}

	// If items table is missing, create it with the latest schema.
	if !itemsExists {
		if err := createItemsTable(db, true); err != nil {
			return err
		}
		return nil
	}

	// Otherwise, check whether migration is required (currency/created_at/price type).
	cols, err := tableColumns(db, "items")
	if err != nil {
		return err
	}
	needCurrency := !hasColumn(cols, "currency")
	needCreatedAt := !hasColumn(cols, "created_at")
	needRealPrice := !isRealAffinity(cols, "price")

	if !needCurrency && !needCreatedAt && !needRealPrice {
		_, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_items_user_type ON items(user_id, item_type)`)
		return err
	}

	currencyExists := hasColumn(cols, "currency")
	createdAtExists := hasColumn(cols, "created_at")

	// Rebuild items table to ensure `price` supports decimals (REAL affinity)
	// and to add missing columns.
	if err := migrateItemsRebuild(db, currencyExists, createdAtExists); err != nil {
		return err
	}
	return nil
}

func tableExists(db *sql.DB, name string) (bool, error) {
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&cnt); err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func tableColumns(db *sql.DB, table string) (map[string]string, error) {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols := make(map[string]string)
	for rows.Next() {
		var (
			cid       int
			name      string
			typ       string
			notnull   int
			dfltValue sql.NullString
			pk        int
		)
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dfltValue, &pk); err != nil {
			return nil, err
		}
		cols[strings.ToLower(name)] = strings.ToLower(typ)
	}
	return cols, rows.Err()
}

func hasColumn(cols map[string]string, col string) bool {
	_, ok := cols[strings.ToLower(col)]
	return ok
}

func isRealAffinity(cols map[string]string, col string) bool {
	typ, ok := cols[strings.ToLower(col)]
	if !ok {
		return false
	}
	return strings.Contains(typ, "real")
}

// sqlExec matches *sql.DB and *sql.Tx for migrations.
type sqlExec interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func createItemsTable(ex sqlExec, includeDefaults bool) error {
	_, err := ex.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			id TEXT PRIMARY KEY NOT NULL,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			price REAL NOT NULL,
			currency TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			item_type INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)
	`)
	if err != nil {
		return err
	}

	if includeDefaults {
		if _, err := ex.Exec(`UPDATE items SET currency='RUB' WHERE currency IS NULL OR currency = ''`); err != nil {
			return err
		}
		if _, err := ex.Exec(`UPDATE items SET created_at=strftime('%s','now') WHERE created_at IS NULL`); err != nil {
			return err
		}
	}

	_, err = ex.Exec(`CREATE INDEX IF NOT EXISTS idx_items_user_type ON items(user_id, item_type)`)
	return err
}

func migrateItemsRebuild(db *sql.DB, currencyExists bool, createdAtExists bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`ALTER TABLE items RENAME TO items_old`); err != nil {
		return err
	}

	// Create with new schema.
	if err := createItemsTable(tx, false); err != nil {
		return err
	}

	currencyExpr := "'RUB'"
	if currencyExists {
		// If column exists, still normalize NULL/empty.
		currencyExpr = "COALESCE(NULLIF(currency,''), 'RUB')"
	}
	createdAtExpr := "strftime('%s','now')"
	if createdAtExists {
		createdAtExpr = "COALESCE(created_at, strftime('%s','now'))"
	}

	// Copy data from old table, filling missing columns where needed.
	query := fmt.Sprintf(`
		INSERT INTO items (id, user_id, title, price, currency, created_at, item_type)
		SELECT
			id, user_id, title, price,
			%s,
			%s,
			item_type
		FROM items_old
	`, currencyExpr, createdAtExpr)

	if _, err := tx.Exec(query); err != nil {
		return err
	}

	if _, err := tx.Exec(`DROP TABLE items_old`); err != nil {
		return err
	}

	return tx.Commit()
}
