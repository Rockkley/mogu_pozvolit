package handlers

import (
	"errors"
	"log/slog"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"net/http"
)

type AuthHandlers struct {
	authUseCase usecase.AuthService
	log         *slog.Logger
}

func NewAuthHandlers(authUC usecase.AuthService, log *slog.Logger) *AuthHandlers {
	return &AuthHandlers{authUseCase: authUC, log: log}
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var body dto.LoginDTO

	if !ReadJSON(w, r, &body) {
		return
	}

	token, userID, nickname, err := h.authUseCase.Login(r.Context(), body)

	if err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())
			return
		}

		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			JsonError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}

		h.log.Error("login", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	Json(w, http.StatusOK, map[string]string{
		"token":    token,
		"user_id":  userID.String(),
		"nickname": nickname,
	})
}

func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	token := extractBearer(r)

	if token == "" {
		JsonError(w, http.StatusUnauthorized, "missing or malformed token")
		return
	}
	if err := h.authUseCase.Logout(r.Context(), token); err != nil {
		h.log.Error("logout", "err", err)
	}

	w.WriteHeader(http.StatusNoContent)
}

// TelegramLogin handles POST /api/auth/telegram.
// Verifies the Telegram Login Widget signature and returns a session token.
// If no account is linked to the telegram_id, a new account is auto-created.
//
// Uses ReadJSONPermissive to tolerate any extra fields Telegram may add.
func (h *AuthHandlers) TelegramLogin(w http.ResponseWriter, r *http.Request) {
	var body dto.TelegramAuthDTO
	if !ReadJSONPermissive(w, r, &body) {
		return
	}

	token, userID, nickname, err := h.authUseCase.LoginWithTelegram(r.Context(), body)
	if err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.log.Error("telegram login", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	Json(w, http.StatusOK, map[string]string{
		"token":    token,
		"user_id":  userID.String(),
		"nickname": nickname,
	})
}

// LinkTelegram handles POST /api/users/{userID}/telegram.
// Associates a Telegram account with the authenticated user.
// Requires auth + ownership middleware.
func (h *AuthHandlers) LinkTelegram(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return
	}

	var body dto.TelegramAuthDTO
	if !ReadJSONPermissive(w, r, &body) {
		return
	}

	if err := h.authUseCase.LinkTelegram(r.Context(), userID, body); err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, apperrors.ErrTelegramIDTaken) {
			JsonError(w, http.StatusConflict, "this Telegram account is already linked to another user")
			return
		}
		h.log.Error("link telegram", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UnlinkTelegram handles DELETE /api/users/{userID}/telegram.
// Removes the Telegram association from the authenticated user. The request
// body carries an optional email/password — required only when the account
// has no password yet, in which case they're set atomically with the unlink
// (see AuthUsecase.UnlinkTelegram). The frontend always sends a JSON body
// (defaulting to {}) so the strict decoder below never sees an empty one.
// Requires auth + ownership middleware. Never logs the user out.
func (h *AuthHandlers) UnlinkTelegram(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return
	}

	var body dto.UnlinkTelegramDTO
	if !ReadJSON(w, r, &body) {
		return
	}

	if err := h.authUseCase.UnlinkTelegram(r.Context(), userID, body); err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, apperrors.ErrEmailTaken) {
			JsonError(w, http.StatusConflict, "email already registered")
			return
		}
		h.log.Error("unlink telegram", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
