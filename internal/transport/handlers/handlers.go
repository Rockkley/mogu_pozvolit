package handlers

import (
	"net/http"

	"mogu_pozvolit/internal/importer"
)

type Handlers struct {
	Users               *UserHandlers
	Auth                *AuthHandlers
	Items               *ItemHandlers
	TelegramBotUsername string
}

func NewHandlers(
	users *UserHandlers,
	auth *AuthHandlers,
	items *ItemHandlers,
	importerSvc *importer.Service,
	telegramBotUsername string,
) *Handlers {
	items.importer = importerSvc
	return &Handlers{
		Users:               users,
		Auth:                auth,
		Items:               items,
		TelegramBotUsername: telegramBotUsername,
	}
}

// AppConfig returns public, non-secret server configuration to the frontend.
// Currently exposes only the Telegram bot username needed to render the
// Login Widget. If Telegram is not configured the field is empty and the
// frontend gracefully hides the button.
func (h *Handlers) AppConfig(w http.ResponseWriter, _ *http.Request) {
	Json(w, http.StatusOK, map[string]any{
		"telegram_bot_username": h.TelegramBotUsername,
	})
}
