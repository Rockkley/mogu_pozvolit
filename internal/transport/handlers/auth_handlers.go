package handlers

import (
	"errors"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase/auth"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/domain/usecase/user"
	"mogu_pozvolit/internal/transport"
	"net/http"
)

type AuthHandlers struct {
	authUseCase auth.AuthUsecase
	userUseCase user.UserUsecase
}

func NewAuthHandlers(authUC auth.AuthUsecase) *AuthHandlers {
	return &AuthHandlers{authUseCase: authUC}
}

func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateUserDTO

	if !transport.ReadJSON(w, r, &body) {
		return
	}

	id, err := h.userUseCase.CreateUser(r.Context(), body)

	if err != nil {
		if transport.IsValidation(err) {
			transport.JsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrEmailTaken) {
			transport.JsonError(w, http.StatusConflict, "email already registered")

			return
		}

		h.log.Error("register", "err", err)
		transport.JsonError(w, http.StatusInternalServerError, "internal error")

		return
	}

	transport.Json(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var body dto.LoginDTO

	if !transport.ReadJSON(w, r, &body) {
		return
	}

	token, err := h.authUseCase.Login(r.Context(), body)

	if err != nil {
		if transport.IsValidation(err) {
			transport.JsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			transport.JsonError(w, http.StatusUnauthorized, "invalid email or password")

			return
		}

		h.log.Error("login", "err", err)
		transport.JsonError(w, http.StatusInternalServerError, "internal error")

		return
	}

	transport.JsonError(w, http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	token := extractBearer(r)

	if token == "" {
		transport.JsonError(w, http.StatusUnauthorized, "missing or malformed token")

		return
	}
	// Logout is idempotent — we don't surface "token not found" errors.
	if err := h.authUseCase.Logout(r.Context(), token); err != nil {
		h.log.Error("logout", "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}
