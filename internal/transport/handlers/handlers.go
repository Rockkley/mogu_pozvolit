package handlers

import "mogu_pozvolit/internal/importer"

type Handlers struct {
	Users *UserHandlers
	Auth  *AuthHandlers
	Items *ItemHandlers
}

func NewHandlers(users *UserHandlers, auth *AuthHandlers, items *ItemHandlers, importerSvc *importer.Service) *Handlers {
	items.importer = importerSvc
	return &Handlers{Users: users, Auth: auth, Items: items}
}
