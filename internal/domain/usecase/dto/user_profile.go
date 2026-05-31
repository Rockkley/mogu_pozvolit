package dto

import (
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
)

type UserProfileDTO struct {
	ID             uuid.UUID `json:"id"`
	FirstName      string    `json:"first_name"`
	SecondName     string    `json:"second_name"`
	Email          string    `json:"email"`
	Salary         float64   `json:"salary"`
	SalaryCurrency string    `json:"salary_currency"`
}

func (d UserProfileDTO) Validate() error {
	if d.ID == uuid.Nil {
		return apperrors.ErrInvalidUserID
	}

	if d.FirstName == "" {
		return apperrors.ErrInvalidFirstName
	}

	if d.SecondName == "" {
		return apperrors.ErrInvalidSecondName
	}

	if d.Email == "" {
		return apperrors.ErrInvalidEmail
	}

	return nil
}
