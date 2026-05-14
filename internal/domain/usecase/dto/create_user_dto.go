package dto

import (
	"net/mail"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/apperrors"
)

const (
	ErrFirstNameTooShort  = "first name must be at least 1 character"
	ErrSecondNameTooShort = "second name must be at least 1 character"
	ErrInvalidEmail       = "email format is invalid"
	ErrPasswordTooShort   = "password must be at least 8 characters"
)

type CreateUserDTO struct {
	FirstName  string `json:"firstName"`
	SecondName string `json:"secondName"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

func (d *CreateUserDTO) Validate() error {
	if utf8.RuneCountInString(d.FirstName) < 1 {
		return apperrors.NewValidation(ErrFirstNameTooShort)
	}

	if utf8.RuneCountInString(d.SecondName) < 1 {
		return apperrors.NewValidation(ErrSecondNameTooShort)
	}

	if _, err := mail.ParseAddress(d.Email); err != nil {
		return apperrors.NewValidation(ErrInvalidEmail)
	}

	if utf8.RuneCountInString(d.Password) < 8 {
		return apperrors.NewValidation(ErrPasswordTooShort)
	}

	return nil
}
