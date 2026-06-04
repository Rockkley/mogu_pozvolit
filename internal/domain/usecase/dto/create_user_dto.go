package dto

import (
	"net/mail"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/apperrors"
)

const (
	ErrNicknameTooShort = "nickname must be at least 1 character"
	ErrInvalidEmail     = "email format is invalid"
	ErrPasswordTooShort = "password must be at least 8 characters"
)

type CreateUserDTO struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (d *CreateUserDTO) Validate() error {
	if utf8.RuneCountInString(d.Nickname) < 1 {
		return apperrors.NewValidation(ErrNicknameTooShort)
	}

	if _, err := mail.ParseAddress(d.Email); err != nil {
		return apperrors.NewValidation(ErrInvalidEmail)
	}

	if utf8.RuneCountInString(d.Password) < 8 {
		return apperrors.NewValidation(ErrPasswordTooShort)
	}

	return nil
}
