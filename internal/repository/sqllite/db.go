package sqllite

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

// Open initialises the SQLite database with the correct connection settings,
// enables WAL mode and foreign keys, then runs schema migrations.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	// Limit to one writer connection BEFORE any other operations.
	// SQLite is not safe for concurrent writes; a second open connection
	// would not inherit the PRAGMAs set below.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	// WAL mode: allows concurrent reads while a write is in progress.
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma journal_mode: %w", err)
	}

	// PRAGMA foreign_keys is a per-connection setting.
	// With MaxOpenConns(1) there is exactly one connection, so this is safe.
	if _, err := db.Exec(`PRAGMA foreign_keys=ON`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma foreign_keys: %w", err)
	}

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	// ── Users table ──────────────────────────────────────────────────────────
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id            TEXT PRIMARY KEY NOT NULL,
			first_name    TEXT NOT NULL,
			second_name   TEXT NOT NULL,
			email         TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL
		)
	`); err != nil {
		return fmt.Errorf("create users table: %w", err)
	}

	// ── Sessions table ───────────────────────────────────────────────────────
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			token_hash TEXT PRIMARY KEY NOT NULL,
			user_id    TEXT NOT NULL,
			expires_at INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)
	`); err != nil {
		return fmt.Errorf("create sessions table: %w", err)
	}
	if _, err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id)
	`); err != nil {
		return fmt.Errorf("index sessions_user_id: %w", err)
	}

	// ── Items table ──────────────────────────────────────────────────────────
	itemsExists, err := tableExists(db, "items")
	if err != nil {
		return err
	}
	if !itemsExists {
		return createItemsTable(db)
	}

	cols, err := tableColumns(db, "items")
	if err != nil {
		return err
	}

	needCurrency := !hasColumn(cols, "currency")
	needCreatedAt := !hasColumn(cols, "created_at")
	needRealPrice := !isAffinity(cols, "price", "real")
	// item_type must be TEXT (was INTEGER in earlier versions).
	needItemTypeText := !isAffinity(cols, "item_type", "text")

	if !needCurrency && !needCreatedAt && !needRealPrice && !needItemTypeText {
		_, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_items_user_type ON items(user_id, item_type)`)
		return err
	}

	return migrateItemsRebuild(db,
		hasColumn(cols, "currency"),
		hasColumn(cols, "created_at"),
	)
}

// createItemsTable creates the items table with the current canonical schema.
func createItemsTable(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			id         TEXT    PRIMARY KEY NOT NULL,
			user_id    TEXT    NOT NULL,
			title      TEXT    NOT NULL,
			price      REAL    NOT NULL,
			currency   TEXT    NOT NULL DEFAULT 'RUB',
			created_at INTEGER NOT NULL,
			item_type  TEXT    NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)
	`); err != nil {
		return fmt.Errorf("create items table: %w", err)
	}
	_, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_items_user_type ON items(user_id, item_type)`)
	return err
}

// migrateItemsRebuild rebuilds the items table to fix schema issues:
//   - price column: INTEGER → REAL
//   - currency column: missing → added
//   - created_at column: missing → added
//   - item_type column: INTEGER (0/1) → TEXT ('wish'/'expense')
func migrateItemsRebuild(db *sql.DB, currencyExists, createdAtExists bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`ALTER TABLE items RENAME TO items_old`); err != nil {
		return fmt.Errorf("rename items: %w", err)
	}

	// Create with new canonical schema (item_type TEXT).
	if _, err := tx.Exec(`
		CREATE TABLE items (
			id         TEXT    PRIMARY KEY NOT NULL,
			user_id    TEXT    NOT NULL,
			title      TEXT    NOT NULL,
			price      REAL    NOT NULL,
			currency   TEXT    NOT NULL DEFAULT 'RUB',
			created_at INTEGER NOT NULL,
			item_type  TEXT    NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)
	`); err != nil {
		return fmt.Errorf("create new items table: %w", err)
	}

	currencyExpr := "'RUB'"
	if currencyExists {
		currencyExpr = "COALESCE(NULLIF(currency,''), 'RUB')"
	}
	createdAtExpr := "strftime('%s','now')"
	if createdAtExists {
		createdAtExpr = "COALESCE(created_at, strftime('%s','now'))"
	}

	// Convert item_type: old rows stored 0 (wish) or 1 (expense) as INTEGER.
	// New rows already stored as text — pass through unchanged.
	itemTypeExpr := `
		CASE
			WHEN TYPEOF(item_type) = 'integer' AND CAST(item_type AS INTEGER) = 0 THEN 'wish'
			WHEN TYPEOF(item_type) = 'integer' AND CAST(item_type AS INTEGER) = 1 THEN 'expense'
			ELSE CAST(item_type AS TEXT)
		END`

	query := fmt.Sprintf(`
		INSERT INTO items (id, user_id, title, price, currency, created_at, item_type)
		SELECT
			id, user_id, title, CAST(price AS REAL),
			%s,
			%s,
			%s
		FROM items_old
	`, currencyExpr, createdAtExpr, itemTypeExpr)

	if _, err := tx.Exec(query); err != nil {
		return fmt.Errorf("copy items: %w", err)
	}
	if _, err := tx.Exec(`DROP TABLE items_old`); err != nil {
		return fmt.Errorf("drop items_old: %w", err)
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_items_user_type ON items(user_id, item_type)`); err != nil {
		return fmt.Errorf("index items: %w", err)
	}

	return tx.Commit()
}

// ── Schema introspection helpers ──────────────────────────────────────────────

func tableExists(db *sql.DB, name string) (bool, error) {
	var cnt int
	if err := db.QueryRow(
		`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name=?`, name,
	).Scan(&cnt); err != nil {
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
			name, typ string
			notnull   int
			dflt      sql.NullString
			pk        int
		)
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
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

// isAffinity reports whether col has a type declaration containing affinity.
// e.g. isAffinity(cols, "price", "real") — true if declared as REAL.
func isAffinity(cols map[string]string, col, affinity string) bool {
	typ, ok := cols[strings.ToLower(col)]
	if !ok {
		return false
	}
	return strings.Contains(typ, strings.ToLower(affinity))
}
