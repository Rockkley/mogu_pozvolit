// Package testutil provides shared test helpers for the mogu_pozvolit test suite.
package testutil

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/repository/sqlite"
)

// NewDB opens an in-memory SQLite database with all goose migrations applied.
// The connection is closed automatically when the test finishes.
func NewDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("testutil.NewDB: open in-memory SQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// ---- Fixture helpers --------------------------------------------------------

// UserFixture holds test user data.
type UserFixture struct {
	ID           uuid.UUID
	Nickname     string
	Email        string
	Password     string // plaintext, for login tests
	PasswordHash string
}

// DefaultUser returns a predictable user fixture.
func DefaultUser() UserFixture {
	return UserFixture{
		ID:           uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		Nickname:     "Тестовый",
		Email:        "test@example.com",
		Password:     "password123",
		PasswordHash: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
	}
}

// AltUser returns a second user fixture for cross-user permission tests.
func AltUser() UserFixture {
	return UserFixture{
		ID:           uuid.MustParse("00000000-0000-0000-0000-000000000002"),
		Nickname:     "Другой",
		Email:        "other@example.com",
		Password:     "otherpass99",
		PasswordHash: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
	}
}

// InsertUser writes a User entity directly into the database, bypassing the usecase
// so password hashing does not run twice.
func InsertUser(t *testing.T, db *sql.DB, u entity.User) {
	t.Helper()
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO users (id, nickname, email, password_hash, salary, salary_currency)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		u.ID.String(), u.Nickname, u.Email, u.PasswordHash,
		u.Salary, u.SalaryCurrency,
	)
	if err != nil {
		t.Fatalf("testutil.InsertUser: %v", err)
	}
}

// InsertItem writes an Item entity directly into the database.
func InsertItem(t *testing.T, db *sql.DB, item entity.Item) {
	t.Helper()
	var periodDays *int
	if item.PeriodDays > 0 {
		periodDays = &item.PeriodDays
	}
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO items (id, user_id, title, price, currency, created_at, item_type,
		                    expense_kind, category, period_code, period_days)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID.String(), item.UserID.String(), item.Title, item.Price, item.Currency,
		item.CreatedAt.UTC().Unix(), string(item.Type),
		string(item.ExpenseKind), string(item.Category), string(item.Period), periodDays,
	)
	if err != nil {
		t.Fatalf("testutil.InsertItem: %v", err)
	}
}

// WishFixture creates a wish Item owned by userID.
func WishFixture(userID uuid.UUID, title string, price float64, currency string) entity.Item {
	return entity.Item{
		ID:        uuid.New(),
		UserID:    userID,
		Title:     title,
		Price:     price,
		Currency:  currency,
		CreatedAt: time.Now().UTC(),
		Type:      entity.Wish,
	}
}

// OneTimeExpenseFixture creates a one-time expense Item.
func OneTimeExpenseFixture(userID uuid.UUID, title string, price float64, category entity.ExpenseCategory) entity.Item {
	return entity.Item{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Price:       price,
		Currency:    "RUB",
		CreatedAt:   time.Now().UTC(),
		Type:        entity.Expense,
		ExpenseKind: entity.ExpenseKindOneTime,
		Category:    category,
	}
}

// RecurringExpenseFixture creates a recurring monthly expense Item.
func RecurringExpenseFixture(userID uuid.UUID, title string, price float64, period entity.RecurringPeriod, periodDays int) entity.Item {
	return entity.Item{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Price:       price,
		Currency:    "RUB",
		CreatedAt:   time.Now().UTC(),
		Type:        entity.Expense,
		ExpenseKind: entity.ExpenseKindRecurring,
		Category:    entity.CategorySubscription,
		Period:      period,
		PeriodDays:  periodDays,
	}
}
