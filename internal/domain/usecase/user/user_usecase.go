package user

import (
	"context"
	"fmt"
	"mogu_pozvolit/internal/domain/apperrors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

type UserUsecase struct {
	repo repository.UserRepositoryInterface
}

func NewUserUsecase(repo repository.UserRepositoryInterface) *UserUsecase {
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
	user := entity.User{
		ID:           id,
		FirstName:    d.FirstName,
		SecondName:   d.SecondName,
		Email:        d.Email,
		PasswordHash: string(hash),
	}

	if err = u.repo.CreateUser(ctx, user); err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

func (u *UserUsecase) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	exists, err := u.repo.UserExists(ctx, userID)

	if err != nil {
		return fmt.Errorf("check user exists: %w", err)
	}

	if !exists {
		return apperrors.ErrUserNotFound
	}

	return u.repo.DeleteUser(ctx, userID)
}
