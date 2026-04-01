package user

import (
	"context"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func (u *UserUsecase) CreateUser(ctx context.Context, dto dto.CreateUserDTO) error {
	if err := dto.Validate(); err != nil {

		return err
	}

	user := &entity.User{
		FirstName:    dto.FirstName,
		SecondName:   dto.SecondName,
		Email:        dto.Email,
		PasswordHash: dto.PasswordHash,
		Targets:      make([]entity.Item, 0),
		Items:        make([]entity.Item, 0),
	}

	if err := u.repo.CreateUser(ctx, *user); err != nil {

		return err
	}

	return nil
}
