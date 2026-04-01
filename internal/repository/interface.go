package repository

import (
	"context"
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
)

type ItemRepository interface {
	AddItem(ctx context.Context, item entity.Item) error
	DeleteItem(ctx context.Context, item entity.Item) error
}

type UserRepository interface {
	CreateUser(ctx context.Context, user entity.User) error
	DeleteUser(ctx context.Context, uuid uuid.UUID) error
}
