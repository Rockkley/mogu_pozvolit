package dto

import (
	"mogu_pozvolit/internal/domain/apperrors"
	"net/mail"
)

type UpdateUserProfileDTO struct {
	FirstName  *string `json:"first_name"`
	SecondName *string `json:"second_name"`
	Email      *string `json:"email"`
}

func (d UpdateUserProfileDTO) Validate() error {
	if d.Email != nil {
		if _, err := mail.ParseAddress(*d.Email); err != nil {
			return apperrors.NewValidation("email format is invalid")
		}
	}

	return nil
}
