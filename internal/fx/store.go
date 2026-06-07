package fx

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Store persists exchange rates so calculations can continue without internet.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

type storedRates struct {
	rates     map[string]float64
	updatedAt time.Time
}

func (s *Store) LoadRates(ctx context.Context, base string) (storedRates, bool, error) {
	base = normalizeCurrencyCode(base)
	if base == "" {
		return storedRates{}, false, nil
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT target_currency, rate, updated_at
		FROM fx_rates
		WHERE base_currency = ?
	`, base)
	if err != nil {
		return storedRates{}, false, fmt.Errorf("load fx rates: %w", err)
	}
	defer rows.Close()

	rates := make(map[string]float64)
	var updatedAtUnix int64
	for rows.Next() {
		var target string
		var rate float64
		var rowUpdatedAt int64
		if err := rows.Scan(&target, &rate, &rowUpdatedAt); err != nil {
			return storedRates{}, false, fmt.Errorf("scan fx rate: %w", err)
		}
		target = normalizeCurrencyCode(target)
		if target == "" || rate <= 0 {
			continue
		}
		rates[target] = rate
		if rowUpdatedAt > updatedAtUnix {
			updatedAtUnix = rowUpdatedAt
		}
	}
	if err := rows.Err(); err != nil {
		return storedRates{}, false, fmt.Errorf("iterate fx rates: %w", err)
	}
	if len(rates) == 0 || updatedAtUnix <= 0 {
		return storedRates{}, false, nil
	}

	return storedRates{rates: rates, updatedAt: time.Unix(updatedAtUnix, 0).UTC()}, true, nil
}

func (s *Store) SaveRates(ctx context.Context, base string, rates map[string]float64, updatedAt time.Time) error {
	base = normalizeCurrencyCode(base)

	if base == "" || len(rates) == 0 {
		return nil
	}

	updatedAtUnix := updatedAt.UTC().Unix()

	tx, err := s.db.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf("begin save fx rates: %w", err)
	}

	defer tx.Rollback()

	if _, err = tx.ExecContext(ctx, `DELETE FROM fx_rates WHERE base_currency = ?`, base); err != nil {
		return fmt.Errorf("delete old fx rates: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO fx_rates (base_currency, target_currency, rate, updated_at)
		VALUES (?, ?, ?, ?)
	`)

	if err != nil {
		return fmt.Errorf("prepare save fx rate: %w", err)
	}

	defer stmt.Close()

	for target, rate := range rates {
		target = normalizeCurrencyCode(target)

		if target == "" || rate <= 0 {
			continue
		}

		if _, err = stmt.ExecContext(ctx, base, target, rate, updatedAtUnix); err != nil {
			return fmt.Errorf("insert fx rate %s/%s: %w", base, target, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit save fx rates: %w", err)
	}
	return nil
}

func (s *Store) Bases(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT base_currency FROM fx_rates ORDER BY base_currency`)

	if err != nil {
		return nil, fmt.Errorf("load fx bases: %w", err)
	}

	defer rows.Close()

	bases := []string{}

	for rows.Next() {
		var base string

		if err = rows.Scan(&base); err != nil {
			return nil, fmt.Errorf("scan fx base: %w", err)
		}

		base = normalizeCurrencyCode(base)

		if base != "" {
			bases = append(bases, base)
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fx bases: %w", err)
	}

	return bases, nil
}

func normalizeCurrencyCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}
