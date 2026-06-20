package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase"
	"mogu_pozvolit/internal/domain/usecase/dto"
)

// PasswordEmailSender is the minimal email surface the transport layer needs.
// Implemented by email.Sender — transport never imports that package directly.
type PasswordEmailSender interface {
	SendPasswordReset(to, newPassword string) error
}

type UserHandlers struct {
	userUseCase usecase.UserService
	email       PasswordEmailSender // nil → dev mode (no email delivery)
	log         *slog.Logger
}

func NewUserHandlers(userUC usecase.UserService, email PasswordEmailSender, log *slog.Logger) *UserHandlers {
	return &UserHandlers{userUseCase: userUC, email: email, log: log}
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

// ResetPassword handles POST /api/password/reset.
//
// Security invariant: the response is always HTTP 200 with the same body,
// regardless of whether the email exists in the database. This prevents
// account enumeration via the password-reset endpoint.
//
// Processing is synchronous — bcrypt inside the usecase equalises latency
// for the "user not found" path through TimingSafeCheck.
func (h *UserHandlers) ResetPassword(w http.ResponseWriter, r *http.Request) {
	const successMsg = "Если аккаунт с таким email существует, письмо с новым паролем отправлено. Проверьте папку «Спам»."

	var body dto.ResetPasswordDTO
	if !ReadJSON(w, r, &body) {
		return
	}

	// Validation failure is silently swallowed — we still return 200.
	if body.Validate() == nil {
		newPassword, userEmail, err := h.userUseCase.ResetPassword(r.Context(), body.Email)
		if err != nil {
			h.log.Error("reset password: usecase", "err", err)
		} else if newPassword != "" {
			// A user was found and their password was updated.
			if h.email != nil {
				if sendErr := h.email.SendPasswordReset(userEmail, newPassword); sendErr != nil {
					h.log.Error("reset password: send email", "err", sendErr, "to", userEmail)
				}
			} else {
				// Dev mode — email sender not wired; the usecase already logged the password.
				h.log.Info("reset password: no email sender configured", "to", userEmail)
			}
		}
	}

	Json(w, http.StatusOK, map[string]string{"message": successMsg})
}

// ChangePassword handles PATCH /api/users/{userID}/password.
// Requires authentication + ownership (same as other /users/{userID} routes).
func (h *UserHandlers) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := OwnerID(w, r)
	if !ok {
		return
	}

	var body dto.ChangePasswordDTO
	if !ReadJSON(w, r, &body) {
		return
	}

	if err := h.userUseCase.ChangePassword(r.Context(), userID, body); err != nil {
		if IsValidation(err) {
			JsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			JsonError(w, http.StatusUnauthorized, "неверный текущий пароль")
			return
		}
		if errors.Is(err, apperrors.ErrUserNotFound) {
			JsonError(w, http.StatusNotFound, "user not found")
			return
		}
		h.log.Error("change password", "err", err)
		JsonError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
