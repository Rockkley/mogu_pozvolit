package apperrors

import "errors"

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrItemNotFound        = errors.New("item not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrEmailTaken          = errors.New("email already taken")
	ErrInvalidToken        = errors.New("invalid or expired token")
	ErrUnsupportedCurrency = errors.New("unsupported currency code")
	ErrEmptyNickname       = errors.New("nickname cannot be empty")
	ErrEmptyEmail          = errors.New("email cannot be empty")
	ErrInvalidNickname     = errors.New("invalid nickname")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidUserID       = errors.New("invalid user id")
	ErrSessionNotFound     = errors.New("session not found")
	// ErrTelegramIDTaken is returned when a Telegram account is already
	// linked to a different user and cannot be linked again.
	ErrTelegramIDTaken = errors.New("telegram account already linked to another user")
)

type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string { return e.Msg }

func NewValidation(msg string) *ValidationError {
	return &ValidationError{Msg: msg}
}
