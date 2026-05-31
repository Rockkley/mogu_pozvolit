package entity

import "github.com/google/uuid"

type User struct {
	ID             uuid.UUID
	FirstName      string
	SecondName     string
	PasswordHash   string
	Email          string
	Salary         float64 // 0 - not set
	SalaryCurrency string
}
