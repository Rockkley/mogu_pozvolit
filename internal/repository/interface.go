package repository

import (
	"context"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
)

type ItemRepository interface {
	AddItem(ctx context.Context, item entity.Item) error
	ListItemsByUserAndType(ctx context.Context, userID uuid.UUID, typ entity.ItemType) ([]entity.Item, error)
	DeleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
}

type UserRepository interface {
	CreateUser(ctx context.Context, user entity.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	UserExists(ctx context.Context, id uuid.UUID) (bool, error)
	GetByEmail(ctx context.Context, email string) (entity.User, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, s entity.Session) error
	GetByToken(ctx context.Context, token string) (entity.Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteExpiredSessions(ctx context.Context) error // для фоновой очистки
}
