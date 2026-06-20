package dto

import (
	"net/mail"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/apperrors"
)

// ResetPasswordDTO carries the email address for a password-reset request.
type ResetPasswordDTO struct {
	Email string `json:"email"`
}

func (d ResetPasswordDTO) Validate() error {
	if _, err := mail.ParseAddress(d.Email); err != nil {
		return apperrors.NewValidation(ErrInvalidEmail)
	}
	return nil
}

// ChangePasswordDTO carries the current and desired new passwords.
type ChangePasswordDTO struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (d ChangePasswordDTO) Validate() error {
	if utf8.RuneCountInString(d.OldPassword) < 1 {
		return apperrors.NewValidation("текущий пароль обязателен")
	}
	if utf8.RuneCountInString(d.NewPassword) < 8 {
		return apperrors.NewValidation(ErrPasswordTooShort)
	}
	return nil
}
