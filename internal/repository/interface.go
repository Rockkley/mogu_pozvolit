package repository

import (
	"context"
	"mogu_pozvolit/internal/repository/props"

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
	FindUser(ctx context.Context, prop props.UserQuery) (entity.User, error)
	UpdateUser(ctx context.Context, user entity.User) error
	GetByEmail(ctx context.Context, email string) (entity.User, error)
}

type SessionRepositoryInterface interface {
	CreateSession(ctx context.Context, s entity.Session) error
	GetByTokenHash(ctx context.Context, token string) (entity.Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteExpiredSessions(ctx context.Context) error // для фоновой очистки
}
