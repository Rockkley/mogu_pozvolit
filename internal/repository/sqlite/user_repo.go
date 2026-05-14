package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"modernc.org/sqlite"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/repository/props"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) CreateUser(ctx context.Context, user entity.User) error {
	_, err := u.db.ExecContext(ctx,
		`INSERT INTO users (id, first_name, second_name, email, password_hash) VALUES (?, ?, ?, ?, ?)`,
		user.ID.String(), user.FirstName, user.SecondName, user.Email, user.PasswordHash,
	)
	if err != nil {
		if isUniqueConstraint(err) {
			return apperrors.ErrEmailTaken
		}

		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

func (u *UserRepository) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	var user entity.User
	var idStr string

	err := u.db.QueryRowContext(ctx,
		`SELECT id, first_name, second_name, email, password_hash FROM users WHERE email = ?`,
		email,
	).Scan(&idStr, &user.FirstName, &user.SecondName, &user.Email, &user.PasswordHash)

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

	err := u.db.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ?`, id.String()).Scan(&dummy)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func isUniqueConstraint(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == 2067 // SQLITE_CONSTRAINT_UNIQUE
}

func (u *UserRepository) FindUser(ctx context.Context, prop props.UserQuery) (entity.User, error) {
	var user entity.User
	var idStr string

	err := u.db.QueryRowContext(ctx,
		`SELECT id, first_name, second_name, email, password_hash FROM users WHERE email = ?`,
		prop.Email,
	).Scan(&idStr, &user.FirstName, &user.SecondName, &user.Email, &user.PasswordHash)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, apperrors.ErrUserNotFound
	}

	if err != nil {
		return entity.User{}, fmt.Errorf("find user: %w", err)
	}

	user.ID, err = uuid.Parse(idStr)

	if err != nil {
		return entity.User{}, fmt.Errorf("parse user id: %w", err)
	}

	return user, nil

}

func (u *UserRepository) UpdateUser(ctx context.Context, user entity.User) error {
	res, err := u.db.ExecContext(ctx,
		`UPDATE users SET first_name = ?, second_name = ?, email = ?, password_hash = ? WHERE id = ?`,
		user.FirstName, user.SecondName, user.Email, user.PasswordHash, user.ID.String(),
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
