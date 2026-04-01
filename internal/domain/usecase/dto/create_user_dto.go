package dto

import (
	"errors"
	"net/mail"
	"unicode/utf8"
)

const ErrFirstNameTooShort = "length of the first name must be greater than 1"
const ErrSecondNameTooShort = "length of the second name must be greater than 1"
const ErrInvalidEmail = "email seems to be of an incorrect format"

type CreateUserDTO struct {
	FirstName    string `json:"firstName"`
	SecondName   string `json:"secondName"`
	PasswordHash string `json:"passwordHash"`
	Email        string `json:"email"`
}

func (dto *CreateUserDTO) Validate() error {

	if utf8.RuneCountInString(dto.FirstName) < 1 {

		return errors.New(ErrFirstNameTooShort)
	}

	if utf8.RuneCountInString(dto.SecondName) < 1 {

		return errors.New(ErrSecondNameTooShort)
	}

	_, err := mail.ParseAddress(dto.Email)

	if err != nil {

		return errors.New(ErrInvalidEmail)
	}

	return nil
}
