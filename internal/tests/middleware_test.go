package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/testutil"
	"mogu_pozvolit/internal/transport/handlers"
)

func TestAuthMiddleware_ValidToken_PassesThrough(t *testing.T) {
	validator := &testutil.MockTokenValidator{UserID: uuid.New()}
	called := false
	handler := handlers.AuthMiddleware(validator)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer sometoken")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, rr.Code)
}

// NEG-AUTH-004
func TestAuthMiddleware_MissingToken_Returns401(t *testing.T) {
	validator := &testutil.MockTokenValidator{UserID: uuid.New()}
	handler := handlers.AuthMiddleware(validator)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.Contains(t, rr.Body.String(), "missing or malformed token")
}

// NEG-AUTH-005
func TestAuthMiddleware_InvalidToken_Returns401(t *testing.T) {
	validator := &testutil.MockTokenValidator{Err: apperrors.ErrInvalidToken}
	handler := handlers.AuthMiddleware(validator)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer badtoken")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.Contains(t, rr.Body.String(), "invalid or expired token")
}

// BOUND-032..033
func TestParseListQuery_PageSize_Bounds(t *testing.T) {
	cases := []struct {
		qs   string
		want int
	}{
		{"pageSize=0", 20},
		{"pageSize=1", 1},
		{"pageSize=200", 200},
		{"pageSize=201", 20},
	}
	for _, tc := range cases {
		t.Run(tc.qs, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tc.qs, nil)
			q := handlers.ParseListQuery(req)
			assert.Equal(t, tc.want, q.PageSize)
		})
	}
}

func TestParseListQuery_CurrencyRegex(t *testing.T) {
	cases := []struct{ base, want string }{
		{"RUB", "RUB"}, {"RUBX", "RUBX"}, {"RU", "RUB"}, {"rub", "RUB"},
	}
	for _, tc := range cases {
		t.Run(tc.base, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?base="+tc.base, nil)
			q := handlers.ParseListQuery(req)
			assert.Equal(t, tc.want, q.BaseCurrency)
		})
	}
}

func TestJsonError_ResponseShape(t *testing.T) {
	rr := httptest.NewRecorder()
	handlers.JsonError(rr, http.StatusBadRequest, "bad input")
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), `"error"`)
	assert.Contains(t, rr.Body.String(), "bad input")
}

func TestIsValidation(t *testing.T) {
	ve := apperrors.NewValidation("msg")
	assert.True(t, handlers.IsValidation(ve))
	assert.False(t, handlers.IsValidation(apperrors.ErrUserNotFound))
}
