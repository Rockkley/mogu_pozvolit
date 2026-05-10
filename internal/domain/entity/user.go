package entity

import "github.com/google/uuid"

type User struct {
	ID           uuid.UUID
	FirstName    string
	SecondName   string
	PasswordHash string
	Email        string
}
