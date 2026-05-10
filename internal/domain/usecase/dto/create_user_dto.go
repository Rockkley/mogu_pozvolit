package dto

import (
	"errors"
	"net/mail"
	"unicode/utf8"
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

func (dto *CreateUserDTO) Validate() error {
	if utf8.RuneCountInString(dto.FirstName) < 1 {
		return errors.New(ErrFirstNameTooShort)
	}
	if utf8.RuneCountInString(dto.SecondName) < 1 {
		return errors.New(ErrSecondNameTooShort)
	}
	if _, err := mail.ParseAddress(dto.Email); err != nil {
		return errors.New(ErrInvalidEmail)
	}
	if utf8.RuneCountInString(dto.Password) < 8 {
		return errors.New(ErrPasswordTooShort)
	}
	return nil
}
