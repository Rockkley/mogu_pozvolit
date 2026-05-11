package dto

import (
	"mogu_pozvolit/internal/domain/apperrors"
	"net/mail"
	"unicode/utf8"
)

type LoginDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (d LoginDTO) Validate() error {
	if _, err := mail.ParseAddress(d.Email); err != nil {
		return apperrors.NewValidation(ErrInvalidEmail)
	}

	if utf8.RuneCountInString(d.Password) < 8 {
		return apperrors.NewValidation(ErrPasswordTooShort)
	}

	return nil
}
