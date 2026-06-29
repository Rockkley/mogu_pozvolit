package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
)

type ItemRepositoryInterface interface {
	AddItem(ctx context.Context, item entity.Item) error
	ListItemsByUserAndType(ctx context.Context, userID uuid.UUID, typ entity.ItemType) ([]entity.Item, error)
	DeleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
}

type UserRepositoryInterface interface {
	CreateUser(ctx context.Context, user entity.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	UserExists(ctx context.Context, id uuid.UUID) (bool, error)
	UpdateUser(ctx context.Context, user entity.User) error
	UpdateLastSeen(ctx context.Context, id uuid.UUID, t time.Time) error
	GetUserByEmail(ctx context.Context, email string) (entity.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (entity.User, error)
	// GetUserByTelegramID looks up a user by their linked Telegram account ID.
	// Returns ErrUserNotFound when no user has this telegram_id.
	GetUserByTelegramID(ctx context.Context, telegramID int64) (entity.User, error)
}

type SessionRepositoryInterface interface {
	CreateSession(ctx context.Context, s entity.Session) error
	GetByTokenHash(ctx context.Context, token string) (entity.Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteExpiredSessions(ctx context.Context) error // для фоновой очистки
}
