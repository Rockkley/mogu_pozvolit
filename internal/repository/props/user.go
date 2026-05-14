package props

type UserQuery struct {
	ID    string `json:"id"`
	Email string `json:"email"`

	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
}
