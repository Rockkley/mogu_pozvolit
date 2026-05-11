package usecase

import (
	"context"
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/usecase/dto"
)

type UserService interface {
	CreateUser(ctx context.Context, d dto.CreateUserDTO) (uuid.UUID, error)
	Login(ctx context.Context, d dto.LoginDTO) (string, error)
}
