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
	userUseCase usecase.UserService
	log         *slog.Logger
}

func NewAuthHandlers(authUC usecase.AuthService, userUC usecase.UserService) *AuthHandlers {
	return &AuthHandlers{authUseCase: authUC, userUseCase: userUC}
}

func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateUserDTO

	if !ReadJSON(w, r, &body) {
		return
	}

	id, err := h.userUseCase.CreateUser(r.Context(), body)

	if err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrEmailTaken) {
			JsonError(w, http.StatusConflict, "email already registered")

			return
		}

		h.log.Error("register", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")

		return
	}

	Json(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var body dto.LoginDTO

	if !ReadJSON(w, r, &body) {
		return
	}

	token, err := h.authUseCase.Login(r.Context(), body)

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

	Json(w, http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	token := extractBearer(r)

	if token == "" {
		JsonError(w, http.StatusUnauthorized, "missing or malformed token")

		return
	}
	// Logout is idempotent — we don't surface "token not found" errors.
	if err := h.authUseCase.Logout(r.Context(), token); err != nil {
		h.log.Error("logout", "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}
