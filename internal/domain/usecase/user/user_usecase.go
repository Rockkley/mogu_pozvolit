package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/password"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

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

	hash, err := password.Hash(d.Password)
	if err != nil {
		return uuid.Nil, fmt.Errorf("hash password: %w", err)
	}

	usr := entity.User{
		ID:              uuid.New(),
		Nickname:        d.Nickname,
		Email:           d.Email,
		PasswordHash:    hash,
		Salary:          0,
		SalaryCurrency:  "RUB",
		DisplayCurrency: "RUB",
		CreatedAt:       time.Now().UTC(),
	}

	if err = u.repo.CreateUser(ctx, usr); err != nil {
		return uuid.Nil, err
	}

	return usr.ID, nil
}

func (u *UserUsecase) UpdateUserProfile(ctx context.Context, userID uuid.UUID, d dto.UpdateUserProfileDTO) error {
	if err := d.Validate(); err != nil {
		return err
	}

	if d.Nickname == nil && d.Email == nil &&
		d.Salary == nil && d.SalaryCurrency == nil &&
		d.FavoriteExpenseID == nil && d.ActiveWishID == nil &&
		d.DisplayCurrency == nil {
		return nil
	}

	usr, err := u.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if d.Nickname != nil {
		usr.Nickname = *d.Nickname
	}
	if d.Email != nil {
		usr.Email = *d.Email
	}
	if d.Salary != nil {
		usr.Salary = *d.Salary
	}
	if d.SalaryCurrency != nil {
		usr.SalaryCurrency = *d.SalaryCurrency
	}

	if d.FavoriteExpenseID != nil {
		if *d.FavoriteExpenseID == "" {
			usr.FavoriteExpenseID = nil
		} else {
			id, parseErr := uuid.Parse(*d.FavoriteExpenseID)
			if parseErr != nil {
				return apperrors.NewValidation("invalid favorite_expense_id: must be a valid UUID")
			}
			usr.FavoriteExpenseID = &id
		}
	}

	if d.ActiveWishID != nil {
		if *d.ActiveWishID == "" {
			usr.ActiveWishID = nil
		} else {
			id, parseErr := uuid.Parse(*d.ActiveWishID)
			if parseErr != nil {
				return apperrors.NewValidation("invalid active_wish_id: must be a valid UUID")
			}
			usr.ActiveWishID = &id
		}
	}

	if d.DisplayCurrency != nil {
		usr.DisplayCurrency = *d.DisplayCurrency
	}

	return u.repo.UpdateUser(ctx, usr)
}

func (u *UserUsecase) GetUserByEmail(ctx context.Context, email string) (dto.UserProfileDTO, error) {
	usr, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return dto.UserProfileDTO{}, err
	}
	return userToDTO(usr), nil
}

func (u *UserUsecase) GetUserByID(ctx context.Context, id uuid.UUID) (dto.UserProfileDTO, error) {
	usr, err := u.repo.GetUserByID(ctx, id)
	if err != nil {
		return dto.UserProfileDTO{}, err
	}
	return userToDTO(usr), nil
}

func (u *UserUsecase) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	return u.repo.DeleteUser(ctx, userID)
}

func userToDTO(usr entity.User) dto.UserProfileDTO {
	favExpenseID := ""
	if usr.FavoriteExpenseID != nil {
		favExpenseID = usr.FavoriteExpenseID.String()
	}

	activeWishID := ""
	if usr.ActiveWishID != nil {
		activeWishID = usr.ActiveWishID.String()
	}

	displayCurrency := usr.DisplayCurrency
	if displayCurrency == "" {
		displayCurrency = "RUB"
	}

	var createdAt, lastSeenAt int64
	if !usr.CreatedAt.IsZero() {
		createdAt = usr.CreatedAt.Unix()
	}
	if !usr.LastSeenAt.IsZero() {
		lastSeenAt = usr.LastSeenAt.Unix()
	}

	return dto.UserProfileDTO{
		ID:                usr.ID,
		Nickname:          usr.Nickname,
		Email:             usr.Email,
		Salary:            usr.Salary,
		SalaryCurrency:    usr.SalaryCurrency,
		FavoriteExpenseID: favExpenseID,
		ActiveWishID:      activeWishID,
		DisplayCurrency:   displayCurrency,
		CreatedAt:         createdAt,
		LastSeenAt:        lastSeenAt,
	}
}
