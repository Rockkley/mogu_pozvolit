package usecase

import (
	"context"
	"github.com/google/uuid"
	authUC "mogu_pozvolit/internal/domain/usecase/auth"
	"mogu_pozvolit/internal/domain/usecase/dto"
	itemUC "mogu_pozvolit/internal/domain/usecase/item_list"
	userUC "mogu_pozvolit/internal/domain/usecase/user"
)

var _ UserService = (*userUC.UserUsecase)(nil)
var _ AuthService = (*authUC.AuthUsecase)(nil)
var _ ItemListService = (*itemUC.ItemListUsecase)(nil)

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
