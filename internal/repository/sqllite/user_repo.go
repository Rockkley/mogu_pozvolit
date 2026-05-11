package sqllite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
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
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (u *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	res, err := u.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id.String())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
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

func (u *UserRepository) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	var user entity.User

	err := u.db.QueryRowContext(ctx,
		`SELECT id, first_name, second_name, email, password_hash FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.FirstName, &user.SecondName, &user.Email, &user.PasswordHash)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, sql.ErrNoRows
	}

	if err != nil {

		return entity.User{}, err
	}

	return user, nil
}
