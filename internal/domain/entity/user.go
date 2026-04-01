package entity

type User struct {
	FirstName    string
	SecondName   string
	PasswordHash string
	Email        string
	Income       float64
	Targets      []Item
	Items        []Item
}
