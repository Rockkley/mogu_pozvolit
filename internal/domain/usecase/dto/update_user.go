package dto

import (
	"net/mail"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/apperrors"
)

type UpdateUserProfileDTO struct {
	FirstName      *string  `json:"first_name"`
	SecondName     *string  `json:"second_name"`
	Email          *string  `json:"email"`
	Salary         *float64 `json:"salary"`
	SalaryCurrency *string  `json:"salary_currency"`
}

func (d UpdateUserProfileDTO) Validate() error {
	if d.FirstName != nil && utf8.RuneCountInString(*d.FirstName) < 1 {
		return apperrors.NewValidation(ErrFirstNameTooShort)
	}

	if d.SecondName != nil && utf8.RuneCountInString(*d.SecondName) < 1 {
		return apperrors.NewValidation(ErrSecondNameTooShort)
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
