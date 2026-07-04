package dto

import (
	"net/mail"
	"unicode/utf8"

	"mogu_pozvolit/internal/domain/apperrors"
)

// TelegramAuthDTO carries the data sent by the Telegram Login Widget.
// Field names match the Telegram specification exactly so they can be
// decoded directly from the widget's JSON callback payload.
//
// Reference: https://core.telegram.org/widgets/login
type TelegramAuthDTO struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"` // optional
	Username  string `json:"username"`  // optional, without "@"
	PhotoURL  string `json:"photo_url"` // optional
	AuthDate  int64  `json:"auth_date"` // Unix timestamp
	Hash      string `json:"hash"`      // HMAC-SHA256 signature
}

// UnlinkTelegramDTO carries the email and password to set when unlinking
// Telegram from an account that has no password yet — pure-Telegram accounts
// created via LoginWithTelegram never set one. Both fields are ignored, and
// Validate() is never called, when the account already has a password; see
// AuthUsecase.UnlinkTelegram for exactly when validation applies.
type UnlinkTelegramDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (d UnlinkTelegramDTO) Validate() error {
	if _, err := mail.ParseAddress(d.Email); err != nil {
		return apperrors.NewValidation(ErrInvalidEmail)
	}
	if utf8.RuneCountInString(d.Password) < 8 {
		return apperrors.NewValidation(ErrPasswordTooShort)
	}
	return nil
}
