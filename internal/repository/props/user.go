package props

import "github.com/google/uuid"

type UserQuery struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`

	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
}
