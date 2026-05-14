package handlers

import (
	"log/slog"
	"mogu_pozvolit/internal/domain/usecase"
)

type Handlers struct {
	log   *slog.Logger
	users usecase.UserService
	auth  usecase.AuthService
	items usecase.ItemListService
}

func NewHandlers(log *slog.Logger, users usecase.UserService, auth usecase.AuthService, items usecase.ItemListService) *Handlers {
	return &Handlers{log: log, users: users, auth: auth, items: items}
}
