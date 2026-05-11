package usecase

import (
	"context"
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/usecase/dto"
)

type UserService interface {
	CreateUser(ctx context.Context, d dto.CreateUserDTO) (uuid.UUID, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type AuthService interface {
	Login(ctx context.Context, d dto.LoginDTO) (string, error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
}

type ItemListService interface {
	AddItem(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	ListItems(ctx context.Context, userID uuid.UUID, typ string) ([]dto.ItemDTO, error)
	DeleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
}
