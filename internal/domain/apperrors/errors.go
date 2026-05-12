package apperrors

import "errors"

// Sentinel errors for cross-layer use via errors.Is.
var (
	ErrUserNotFound        = errors.New("user not found")
	ErrItemNotFound        = errors.New("item not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrEmailTaken          = errors.New("email already taken")
	ErrInvalidToken        = errors.New("invalid or expired token")
	ErrForbidden           = errors.New("forbidden")
	ErrUnsupportedCurrency = errors.New("unsupported currency code")
)

// ValidationError carries user-facing validation messages.
// Use errors.As to detect it in the transport layer.
type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string { return e.Msg }

// NewValidation wraps a validation message as a typed error.
func NewValidation(msg string) *ValidationError {
	return &ValidationError{Msg: msg}
}
