package handlers

import "mogu_pozvolit/internal/importer"

type Handlers struct {
	Users    *UserHandlers
	Auth     *AuthHandlers
	Items    *ItemHandlers
	importer *importer.Service
}

func NewHandlers(users *UserHandlers, auth *AuthHandlers, items *ItemHandlers, importerSvc *importer.Service) *Handlers {
	return &Handlers{Users: users, Auth: auth, Items: items, importer: importerSvc}
}
