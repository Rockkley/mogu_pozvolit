package dto

import "mogu_pozvolit/internal/domain/apperrors"

type LoginDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (d LoginDTO) Validate() error {
	if d.Email == "" {
		return &apperrors.ValidationError{Msg: "email is required"}
	}

	if d.Password == "" {
		return &apperrors.ValidationError{Msg: "password is required"}
	}
	return nil
}
