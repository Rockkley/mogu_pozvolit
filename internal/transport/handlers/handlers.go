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
	// TelegramBotID is the numeric bot ID (not the secret token), used by the
	// frontend's Telegram.Login.auth() JS SDK call. Safe to expose — see
	// config.Config.TelegramBotID for why it isn't sensitive.
	TelegramBotID string
}

func NewHandlers(
	users *UserHandlers,
	auth *AuthHandlers,
	items *ItemHandlers,
	importerSvc *importer.Service,
	telegramBotUsername string,
	telegramBotID string,
) *Handlers {
	items.importer = importerSvc
	return &Handlers{
		Users:               users,
		Auth:                auth,
		Items:               items,
		TelegramBotUsername: telegramBotUsername,
		TelegramBotID:       telegramBotID,
	}
}

// AppConfig returns public, non-secret server configuration to the frontend.
// Exposes the Telegram bot username and numeric bot ID needed to render the
// Login Widget via the Telegram.Login.auth() JS SDK call. If Telegram is not
// configured both fields are empty and the frontend gracefully hides the
// button.
func (h *Handlers) AppConfig(w http.ResponseWriter, _ *http.Request) {
	Json(w, http.StatusOK, map[string]any{
		"telegram_bot_username": h.TelegramBotUsername,
		"telegram_bot_id":       h.TelegramBotID,
	})
}
