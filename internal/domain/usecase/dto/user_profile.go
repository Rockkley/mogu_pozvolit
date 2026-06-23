package dto

import (
	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
)

type UserProfileDTO struct {
	ID                uuid.UUID `json:"id"`
	Nickname          string    `json:"nickname"`
	Email             string    `json:"email"`
	Salary            float64   `json:"salary"`
	SalaryCurrency    string    `json:"salary_currency"`
	FavoriteExpenseID string    `json:"favorite_expense_id,omitempty"`
	ActiveWishID      string    `json:"active_wish_id,omitempty"`
	// DisplayCurrency is the ISO 4217 code used for price conversion on the home screen.
	DisplayCurrency string `json:"display_currency"`
	// CreatedAt is the unix timestamp of registration (0 for legacy users).
	CreatedAt int64 `json:"created_at"`
	// LastSeenAt is the unix timestamp of the most recent successful login (0 if never recorded).
	LastSeenAt      int64   `json:"last_seen_at"`
	Cushion         float64 `json:"cushion"`
	CushionCurrency string  `json:"cushion_currency"`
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
