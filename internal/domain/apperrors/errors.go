package apperrors

import "errors"

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrEmailTaken      = errors.New("email already taken")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrEmailMissing    = errors.New("email is required")
	ErrPasswordMissing = errors.New("password is required")
)

type ValidationError struct {
	Msg string
}

func (e *ValidationError) Error() string { return e.Msg }
