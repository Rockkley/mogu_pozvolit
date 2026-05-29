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

	token, userID, firstName, err := h.authUseCase.Login(r.Context(), body)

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
		"token":      token,
		"user_id":    userID.String(),
		"first_name": firstName,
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
