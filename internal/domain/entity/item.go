package entity

import (
	"time"

	"github.com/google/uuid"
)

type ItemType string

const (
	Wish    ItemType = "wish"
	Expense ItemType = "expense"
)

type Item struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Title     string
	Price     float64
	Currency  string
	CreatedAt time.Time
	Type      ItemType
}
