package user

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

// UserUsecase manages user accounts (creation, profile).
// Authentication (login, token) lives in auth.AuthUsecase — different change reasons.
type UserUsecase struct {
	repo repository.UserRepositoryInterface
}

func New(repo repository.UserRepositoryInterface) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (u *UserUsecase) CreateUser(ctx context.Context, d dto.CreateUserDTO) (uuid.UUID, error) {
	if err := d.Validate(); err != nil {
		return uuid.Nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(d.Password), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil, fmt.Errorf("hash password: %w", err)
	}

	id := uuid.New()
	usr := entity.User{
		ID:           id,
		FirstName:    d.FirstName,
		SecondName:   d.SecondName,
		Email:        d.Email,
		PasswordHash: string(hash),
	}

	if err = u.repo.CreateUser(ctx, usr); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}
