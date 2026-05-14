package apperrors

import "errors"

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrItemNotFound        = errors.New("item not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrEmailTaken          = errors.New("email already taken")
	ErrInvalidToken        = errors.New("invalid or expired token")
	ErrForbidden           = errors.New("forbidden")
	ErrUnsupportedCurrency = errors.New("unsupported currency code")
	ErrEmptyFirstName      = errors.New("first name cannot be empty")
	ErrEmptySecondName     = errors.New("second name cannot be empty")
	ErrEmptyEmail          = errors.New("email cannot be empty")
)

type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string { return e.Msg }

func NewValidation(msg string) *ValidationError {
	return &ValidationError{Msg: msg}
}
