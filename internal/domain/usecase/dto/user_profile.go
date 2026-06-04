package dto

import (
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
)

type UserProfileDTO struct {
	ID             uuid.UUID `json:"id"`
	Nickname       string    `json:"nickname"`
	Email          string    `json:"email"`
	Salary         float64   `json:"salary"`
	SalaryCurrency string    `json:"salary_currency"`
}

func (d UserProfileDTO) Validate() error {
	if d.ID == uuid.Nil {
		return apperrors.ErrInvalidUserID
	}

	if d.Nickname == "" {
		return apperrors.ErrInvalidNickname
	}

	if d.Email == "" {
		return apperrors.ErrInvalidEmail
	}

	return nil
}
