package dto

import (
	"net/mail"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/apperrors"
)

type UpdateUserProfileDTO struct {
	Nickname          *string  `json:"nickname"`
	Email             *string  `json:"email"`
	Salary            *float64 `json:"salary"`
	SalaryCurrency    *string  `json:"salary_currency"`
	FavoriteExpenseID *string  `json:"favorite_expense_id"` // UUID string, or "" to clear
	ActiveWishID      *string  `json:"active_wish_id"`      // UUID string, or "" to clear
}

func (d UpdateUserProfileDTO) Validate() error {
	if d.Nickname != nil && utf8.RuneCountInString(*d.Nickname) < 1 {
		return apperrors.NewValidation(ErrNicknameTooShort)
	}

	if d.Email != nil {
		if _, err := mail.ParseAddress(*d.Email); err != nil {
			return apperrors.NewValidation(ErrInvalidEmail)
		}
	}

	if d.Salary != nil && *d.Salary < 0 {
		return apperrors.NewValidation("salary must not be negative")
	}

	if d.SalaryCurrency != nil && utf8.RuneCountInString(*d.SalaryCurrency) == 0 {
		return apperrors.NewValidation("salary currency must not be empty")
	}

	return nil
}
