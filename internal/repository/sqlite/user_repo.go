package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"modernc.org/sqlite"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) CreateUser(ctx context.Context, user entity.User) error {
	createdAt := user.CreatedAt.UTC().Unix()
	if createdAt <= 0 {
		createdAt = time.Now().UTC().Unix()
	}

	_, err := u.db.ExecContext(ctx,
		`INSERT INTO users (id, nickname, email, password_hash, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		user.ID.String(), user.Nickname, user.Email, user.PasswordHash, createdAt,
	)
	if err != nil {
		if isUniqueConstraint(err) {
			return apperrors.ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (u *UserRepository) GetUserByEmail(ctx context.Context, email string) (entity.User, error) {
	var user entity.User
	var idStr string
	var favExpenseIDStr sql.NullString
	var activeWishIDStr sql.NullString
	var createdAtUnix int64
	var lastSeenAtUnix int64

	err := u.db.QueryRowContext(ctx,
		`SELECT id, nickname, email, password_hash, salary, salary_currency,
       			cushion, cushion_currency,
		        favorite_expense_id, active_wish_id, display_currency,
		        created_at, last_seen_at
		 FROM users WHERE email = ?`,
		email,
	).Scan(
		&idStr,
		&user.Nickname,
		&user.Email, &user.PasswordHash,
		&user.Salary, &user.SalaryCurrency,
		&user.Cushion, &user.CushionCurrency,
		&favExpenseIDStr,
		&activeWishIDStr,
		&user.DisplayCurrency,
		&createdAtUnix,
		&lastSeenAtUnix,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, apperrors.ErrUserNotFound
	}
	if err != nil {
		return entity.User{}, fmt.Errorf("get user by email: %w", err)
	}

	user.ID, err = uuid.Parse(idStr)
	if err != nil {
		return entity.User{}, fmt.Errorf("parse user id: %w", err)
	}

	if favExpenseIDStr.Valid && favExpenseIDStr.String != "" {
		id, parseErr := uuid.Parse(favExpenseIDStr.String)
		if parseErr == nil {
			user.FavoriteExpenseID = &id
		}
	}

	if activeWishIDStr.Valid && activeWishIDStr.String != "" {
		id, parseErr := uuid.Parse(activeWishIDStr.String)
		if parseErr == nil {
			user.ActiveWishID = &id
		}
	}

	if createdAtUnix > 0 {
		user.CreatedAt = time.Unix(createdAtUnix, 0).UTC()
	}
	if lastSeenAtUnix > 0 {
		user.LastSeenAt = time.Unix(lastSeenAtUnix, 0).UTC()
	}

	return user, nil
}

func (u *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (entity.User, error) {
	var user entity.User
	var idStr string
	var favExpenseIDStr sql.NullString
	var activeWishIDStr sql.NullString
	var createdAtUnix int64
	var lastSeenAtUnix int64

	err := u.db.QueryRowContext(ctx,
		`SELECT id, nickname, email, password_hash, salary, salary_currency,
       			cushion, cushion_currency,
		        favorite_expense_id, active_wish_id, display_currency,
		        created_at, last_seen_at
		 FROM users WHERE id = ?`,
		id.String(),
	).Scan(
		&idStr,
		&user.Nickname,
		&user.Email, &user.PasswordHash,
		&user.Salary, &user.SalaryCurrency,
		&user.Cushion, &user.CushionCurrency,
		&favExpenseIDStr,
		&activeWishIDStr,
		&user.DisplayCurrency,
		&createdAtUnix,
		&lastSeenAtUnix,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, apperrors.ErrUserNotFound
	}

	if err != nil {
		return entity.User{}, fmt.Errorf("get user by id: %w", err)
	}

	user.ID, err = uuid.Parse(idStr)

	if err != nil {
		return entity.User{}, fmt.Errorf("parse user id: %w", err)
	}

	if favExpenseIDStr.Valid && favExpenseIDStr.String != "" {
		id, parseErr := uuid.Parse(favExpenseIDStr.String)

		if parseErr == nil {
			user.FavoriteExpenseID = &id
		}
	}

	if activeWishIDStr.Valid && activeWishIDStr.String != "" {
		id, parseErr := uuid.Parse(activeWishIDStr.String)

		if parseErr == nil {
			user.ActiveWishID = &id
		}
	}

	if createdAtUnix > 0 {
		user.CreatedAt = time.Unix(createdAtUnix, 0).UTC()
	}

	if lastSeenAtUnix > 0 {
		user.LastSeenAt = time.Unix(lastSeenAtUnix, 0).UTC()
	}

	return user, nil
}

func (u *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	res, err := u.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id.String())

	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	n, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if n == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}

func (u *UserRepository) UserExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var dummy string

	err := u.db.QueryRowContext(ctx,
		`SELECT id FROM users WHERE id = ?`, id.String(),
	).Scan(&dummy)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func (u *UserRepository) UpdateUser(ctx context.Context, user entity.User) error {
	var favExpenseID, activeWishID sql.NullString

	if user.FavoriteExpenseID != nil {
		favExpenseID = sql.NullString{String: user.FavoriteExpenseID.String(), Valid: true}
	}

	if user.ActiveWishID != nil {
		activeWishID = sql.NullString{String: user.ActiveWishID.String(), Valid: true}
	}

	res, err := u.db.ExecContext(ctx,
		`UPDATE users
		 SET nickname = ?, email = ?, password_hash = ?,
		     salary = ?, salary_currency = ?,
		     cushion = ?, cushion_currency = ?,
		     favorite_expense_id = ?, active_wish_id = ?,
		     display_currency = ?
		 WHERE id = ?`,
		user.Nickname, user.Email, user.PasswordHash,
		user.Salary, user.SalaryCurrency,
		user.Cushion, user.CushionCurrency,
		favExpenseID, activeWishID,
		user.DisplayCurrency,
		user.ID.String(),
	)

	if err != nil {
		if isUniqueConstraint(err) {
			return apperrors.ErrEmailTaken
		}

		return fmt.Errorf("update user: %w", err)
	}

	n, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if n == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}

// UpdateLastSeen records the login timestamp. Called after every successful login.
// Uses a separate lightweight UPDATE rather than a full UpdateUser to avoid
// overwriting concurrent profile edits and to keep the auth hot path minimal.

func (u *UserRepository) UpdateLastSeen(ctx context.Context, id uuid.UUID, t time.Time) error {
	_, err := u.db.ExecContext(ctx,
		`UPDATE users SET last_seen_at = ? WHERE id = ?`,
		t.UTC().Unix(), id.String(),
	)

	if err != nil {
		return fmt.Errorf("update last_seen_at: %w", err)
	}

	return nil
}

func isUniqueConstraint(err error) bool {
	var sqliteErr *sqlite.Error

	if errors.As(err, &sqliteErr) && sqliteErr.Code() == 2067 {
		return true
	}

	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
