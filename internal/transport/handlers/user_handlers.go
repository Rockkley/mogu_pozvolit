package handlers

import (
	"errors"
	"log/slog"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"net/http"
)

type UserHandlers struct {
	userUseCase usecase.UserService
	log         *slog.Logger
}

func NewUserHandlers(userUC usecase.UserService, log *slog.Logger) *UserHandlers {
	return &UserHandlers{userUseCase: userUC, log: log}
}

func (h *UserHandlers) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)

	if !ok {
		return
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
		return
	}

	var body dto.UpdateProfileDTO

	if !ReadJSON(w, r, &body) {
		return
	}

	err := h.userUseCase.UpdateUserProfile(r.Context(), userID, body)

	if err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())

			return
		}

		if errors.Is(err, apperrors.ErrUserNotFound) {
			JsonError(w, http.StatusNotFound, "user not found")

			return
		}

		h.log.Error("update profile", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
