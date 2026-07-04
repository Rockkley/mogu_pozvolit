package user

import (
	"context"
	"errors"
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
		Cushion:         0,
		CushionCurrency: "RUB",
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
		d.Cushion == nil && d.CushionCurrency == nil &&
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
	if d.Cushion != nil {
		usr.Cushion = *d.Cushion
	}
	if d.CushionCurrency != nil {
		usr.CushionCurrency = *d.CushionCurrency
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

// ResetPassword generates a new random password for the account with the given
// email. If no account exists for that email the function returns ("", "", nil)
// so the caller cannot distinguish the two outcomes (email-enumeration
// prevention). A bcrypt timing-safe check is still performed to equalise
// latency.
//
// When a user is found the new password hash is persisted immediately.
// The caller receives (newPassword, userEmail) and is responsible for
// delivering newPassword to the user (e.g. via email).
func (u *UserUsecase) ResetPassword(ctx context.Context, email string) (newPassword, userEmail string, err error) {
	usr, fetchErr := u.repo.GetUserByEmail(ctx, email)
	if fetchErr != nil {
		if errors.Is(fetchErr, apperrors.ErrUserNotFound) {
			// Equalise response time — prevent email enumeration via timing.
			password.TimingSafeCheck(email)
			return "", "", nil
		}
		return "", "", fmt.Errorf("reset password: get user: %w", fetchErr)
	}

	generated, genErr := password.GenerateRandom(12)
	if genErr != nil {
		return "", "", fmt.Errorf("reset password: generate: %w", genErr)
	}

	hash, hashErr := password.Hash(generated)
	if hashErr != nil {
		return "", "", fmt.Errorf("reset password: hash: %w", hashErr)
	}

	usr.PasswordHash = hash
	if updateErr := u.repo.UpdateUser(ctx, usr); updateErr != nil {
		return "", "", fmt.Errorf("reset password: update: %w", updateErr)
	}

	return generated, usr.Email, nil
}

// ChangePassword verifies oldPassword against the stored hash and, on success,
// replaces it with a hash of newPassword.
func (u *UserUsecase) ChangePassword(ctx context.Context, userID uuid.UUID, d dto.ChangePasswordDTO) error {
	if err := d.Validate(); err != nil {
		return err
	}

	usr, err := u.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if !password.Verify(usr.PasswordHash, d.OldPassword) {
		return apperrors.ErrInvalidCredentials
	}

	hash, err := password.Hash(d.NewPassword)
	if err != nil {
		return fmt.Errorf("change password: hash: %w", err)
	}

	usr.PasswordHash = hash
	return u.repo.UpdateUser(ctx, usr)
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

	cushionCurrency := usr.CushionCurrency
	if cushionCurrency == "" {
		cushionCurrency = "RUB"
	}

	return dto.UserProfileDTO{
		ID:                usr.ID,
		Nickname:          usr.Nickname,
		Email:             usr.Email,
		Salary:            usr.Salary,
		SalaryCurrency:    usr.SalaryCurrency,
		Cushion:           usr.Cushion,
		CushionCurrency:   cushionCurrency,
		FavoriteExpenseID: favExpenseID,
		ActiveWishID:      activeWishID,
		DisplayCurrency:   displayCurrency,
		CreatedAt:         createdAt,
		LastSeenAt:        lastSeenAt,
		HasTelegram:       usr.TelegramID != nil,
		TelegramUsername:  usr.TelegramUsername,
		HasPassword:       usr.PasswordHash != "",
	}
}
