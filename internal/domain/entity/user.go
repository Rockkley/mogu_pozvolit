package entity

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID                uuid.UUID
	Nickname          string
	PasswordHash      string
	Email             string
	Salary            float64
	SalaryCurrency    string
	FavoriteExpenseID *uuid.UUID
	ActiveWishID      *uuid.UUID
	DisplayCurrency   string
	CreatedAt         time.Time
	LastSeenAt        time.Time
	Cushion           float64 // safety cushion amount
	CushionCurrency   string  // ISO 4217 code for cushion amount
	// TelegramID is nil for users who have not linked Telegram.
	// Pure-Telegram users (no email/password) always have this set.
	TelegramID       *int64
	TelegramUsername string // Telegram @username without the "@"; may be empty

}
