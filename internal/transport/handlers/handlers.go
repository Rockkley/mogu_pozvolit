package handlers

import (
	"log/slog"
)

type Handlers struct {
	log   *slog.Logger
	Users UserHandlers
	Auth  AuthHandlers
	Items ItemHandlers
}

func NewHandlers(log *slog.Logger, users UserHandlers, auth AuthHandlers, items ItemHandlers) *Handlers {
	return &Handlers{log: log, Users: users, Auth: auth, Items: items}
}
