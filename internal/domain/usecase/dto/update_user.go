package dto

import "mogu_pozvolit/internal/domain/apperrors"

type UpdateUserProfileDTO struct {
	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
	Email      string `json:"email"`
}

func (d UpdateUserProfileDTO) Validate() error {
	if d.FirstName == "" {
		return apperrors.ErrEmptyFirstName
	}

	if d.SecondName == "" {
		return apperrors.ErrEmptySecondName
	}

	if d.Email == "" {
		return apperrors.ErrEmptyEmail
	}

	return nil
}
