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
}
