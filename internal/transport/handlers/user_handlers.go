package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/domain/usecase/dto"
)

type UserHandlers struct {
	userUseCase usecase.UserService
	log         *slog.Logger
}

func NewUserHandlers(userUC usecase.UserService, log *slog.Logger) *UserHandlers {
	return &UserHandlers{userUseCase: userUC, log: log}
}

func (h *UserHandlers) Register(w http.ResponseWriter, r *http.Request) {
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

func (h *UserHandlers) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return // OwnerID уже записал ответ
	}

	profile, err := h.userUseCase.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			JsonError(w, http.StatusNotFound, "user not found")
			return
		}
		h.log.Error("get profile", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	Json(w, http.StatusOK, profile)
}

func (h *UserHandlers) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return // OwnerID уже записал ответ
	}

	var body dto.UpdateUserProfileDTO
	if !ReadJSON(w, r, &body) {
		return
	}

	if err := h.userUseCase.UpdateUserProfile(r.Context(), userID, body); err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, apperrors.ErrUserNotFound) {
			JsonError(w, http.StatusNotFound, "user not found")
			return
		}
		if errors.Is(err, apperrors.ErrEmailTaken) {
			JsonError(w, http.StatusConflict, "email already registered")
			return
		}
		h.log.Error("update profile", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
