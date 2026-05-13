package sqllite

import (
	"database/sql"
	"embed"
	"fmt"
	"github.com/pressly/goose/v3"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Open initialises the SQLite database:
//  1. Sets connection pool to one writer (SQLite limitation).
//  2. Enables WAL journal and foreign-key enforcement.
//  3. Runs all pending goose migrations from the embedded migrations/ directory.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	// Must be set BEFORE any queries — PRAGMAs are per-connection and
	// SQLite is unsafe for concurrent writes.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	// WAL allows concurrent reads while a write is in progress.
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma journal_mode: %w", err)
	}

	// foreign_keys is per-connection; safe because MaxOpenConns=1.
	if _, err := db.Exec(`PRAGMA foreign_keys=ON`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma foreign_keys: %w", err)
	}

	if err := runMigrations(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}

	return db, nil
}

// runMigrations applies all pending goose migrations embedded in migrations/*.sql.
// goose tracks applied versions in the goose_db_version table it manages itself.
func runMigrations(db *sql.DB) error {
	// Point goose at the embedded FS instead of the real filesystem.
	goose.SetBaseFS(migrationsFS)

	// "sqlite3" is the goose dialect for SQLite — independent of the
	// driver name ("sqlite") used by modernc.org/sqlite.
	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("goose set dialect: %w", err)
	}

	// Up applies every migration whose version is not yet in goose_db_version.
	// Each migration runs in its own transaction; failure stops the sequence.
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	return nil
}
