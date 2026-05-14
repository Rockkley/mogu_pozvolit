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
	UpdateUserProfile(ctx context.Context, userID uuid.UUID, d dto.UpdateUserProfileDTO) error
	GetUserByEmail(ctx context.Context, email string) (dto.UserProfileDTO, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (dto.UserProfileDTO, error)
}

type AuthService interface {
	Login(ctx context.Context, d dto.LoginDTO) (string, error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
}

type ItemListService interface {
	AddWish(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	AddExpense(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	ListWishes(ctx context.Context, userID uuid.UUID, q item_list.ListQuery) (item_list.ListResult, error)
	ListExpenses(ctx context.Context, userID uuid.UUID, q item_list.ListQuery) (item_list.ListResult, error)
	DeleteWish(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
	DeleteExpense(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
	Calculate(ctx context.Context, userID uuid.UUID, q item_list.ListQuery) (*item_list.CalculateResult, error)
	SupportedCurrencies(ctx context.Context, base string) ([]string, error)
}
