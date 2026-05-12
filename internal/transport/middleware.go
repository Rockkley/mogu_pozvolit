package transport

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// TokenValidator is the only auth surface the transport layer depends on.
// Implemented by auth.AuthUsecase — transport never imports the usecase package directly.
type TokenValidator interface {
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
}

type ctxKey int

const ctxKeyUserID ctxKey = iota

// AuthMiddleware extracts the Bearer token, validates it, and stores
// the authenticated userID in the request context.
func AuthMiddleware(v TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearer(r)
			if token == "" {
				jsonError(w, http.StatusUnauthorized, "missing or malformed token")
				return
			}
			userID, err := v.ValidateToken(r.Context(), token)
			if err != nil {
				jsonError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			ctx := context.WithValue(r.Context(), ctxKeyUserID, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OwnershipMiddleware ensures the authenticated user matches the {userID} URL parameter.
// Must be applied after AuthMiddleware (depends on ctxKeyUserID being set).
func OwnershipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authedUserID, ok := r.Context().Value(ctxKeyUserID).(uuid.UUID)
		if !ok || authedUserID == uuid.Nil {
			jsonError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}

		paramStr := chi.URLParam(r, "userID")
		paramUserID, err := uuid.Parse(paramStr)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "invalid user id")
			return
		}

		if authedUserID != paramUserID {
			jsonError(w, http.StatusForbidden, "forbidden")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// userIDFromCtx retrieves the authenticated userID set by AuthMiddleware.
// Returns uuid.Nil if not present — callers must check.
func userIDFromCtx(r *http.Request) (uuid.UUID, bool) {
	id, ok := r.Context().Value(ctxKeyUserID).(uuid.UUID)
	return id, ok && id != uuid.Nil
}

// extractBearer parses "Authorization: Bearer <token>" and returns the raw token.
// Returns empty string if the header is absent or malformed.
func extractBearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
