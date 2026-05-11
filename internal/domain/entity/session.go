package entity

import (
	"github.com/google/uuid"
	"time"
)

type Session struct {
	TokenHash string
	UserID    uuid.UUID
	ExpiresAt time.Time
}

func (s Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}
