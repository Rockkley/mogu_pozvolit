package handlers

type Handlers struct {
	Users *UserHandlers
	Auth  *AuthHandlers
	Items *ItemHandlers
}

func NewHandlers(users *UserHandlers, auth *AuthHandlers, items *ItemHandlers) *Handlers {
	return &Handlers{Users: users, Auth: auth, Items: items}
}
