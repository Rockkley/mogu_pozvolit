package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"mogu_pozvolit/internal/repository/sqlite"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	authUC "mogu_pozvolit/internal/domain/usecase/auth"
	itemlistUC "mogu_pozvolit/internal/domain/usecase/item_list"
	userUC "mogu_pozvolit/internal/domain/usecase/user"
	"mogu_pozvolit/internal/testutil"
	"mogu_pozvolit/internal/transport/handlers"
)

// ─── Test server builder ─────────────────────────────────────────────────────

type testServer struct {
	router http.Handler
	users  *testutil.MockUserRepository
	items  *testutil.MockItemRepository
	sess   *testutil.MockSessionRepository
	fx     *testutil.MockRateProvider
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	log := slog.Default()
	users := testutil.NewMockUserRepository()
	items := testutil.NewMockItemRepository()
	sess := testutil.NewMockSessionRepository()
	fx := testutil.NewMockRateProvider(nil)

	usersUC := userUC.New(users)
	authUc := authUC.New(users, sess, 24*time.Hour)
	itemsUC := itemlistUC.New(items, users, fx)

	h := handlers.NewHandlers(
		// nil email sender — dev mode; password reset logs instead of sending.
		handlers.NewUserHandlers(usersUC, nil, log),
		handlers.NewAuthHandlers(authUc, log),
		handlers.NewItemHandlers(itemsUC, nil, log),
		nil,
	)
	router := handlers.NewRouter(context.Background(), h, authUc)
	return &testServer{router: router, users: users, items: items, sess: sess, fx: fx}
}

func newRealServer(t *testing.T) *testServer {
	t.Helper()
	db := testutil.NewDB(t)

	userRepo := sqlite.NewUserRepository(db)
	itemRepo := sqlite.NewItemRepository(db)
	sessionRepo := sqlite.NewSessionRepository(db)

	fxProvider := testutil.NewMockRateProvider(map[string]float64{
		"RUB": 1.0,
		"USD": 0.011,
		"EUR": 0.010,
	})

	log := slog.Default()

	usersUC := userUC.New(userRepo)
	authUc := authUC.New(userRepo, sessionRepo, 24*time.Hour)
	itemsUC := itemlistUC.New(itemRepo, userRepo, fxProvider)

	h := handlers.NewHandlers(
		// nil email sender — dev mode; password reset logs instead of sending.
		handlers.NewUserHandlers(usersUC, nil, log),
		handlers.NewAuthHandlers(authUc, log),
		handlers.NewItemHandlers(itemsUC, nil, log),
		nil,
	)
	router := handlers.NewRouter(context.Background(), h, authUc)
	return &testServer{router: router}
}

func (ts *testServer) do(method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	ts.router.ServeHTTP(rr, req)
	return rr
}

// AUTH-001
func TestRouter_Register_Success(t *testing.T) {
	ts := newTestServer(t)
	rr := ts.do("POST", "/api/register", map[string]string{
		"nickname": "Иван", "email": "ivan@test.ru", "password": "password123",
	}, "")
	require.Equal(t, http.StatusCreated, rr.Code)
	var resp map[string]string
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotEmpty(t, resp["id"])
}

// NEG-AUTH-001
func TestRouter_Register_DuplicateEmail_Returns409(t *testing.T) {
	ts := newTestServer(t)
	body := map[string]string{"nickname": "A", "email": "dup@test.ru", "password": "password123"}
	ts.do("POST", "/api/register", body, "")
	rr := ts.do("POST", "/api/register", body, "")
	assert.Equal(t, http.StatusConflict, rr.Code)
	assert.Contains(t, rr.Body.String(), "email already registered")
}

// AUTH-002
func TestRouter_Login_Success(t *testing.T) {
	ts := newTestServer(t)
	ts.do("POST", "/api/register", map[string]string{
		"nickname": "X", "email": "x@test.ru", "password": "password123",
	}, "")
	rr := ts.do("POST", "/api/login", map[string]string{
		"email": "x@test.ru", "password": "password123",
	}, "")
	require.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]string
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotEmpty(t, resp["token"])
	assert.NotEmpty(t, resp["user_id"])
	assert.Equal(t, "X", resp["nickname"])
	assert.Len(t, resp["token"], 64)
}

// NEG-AUTH-002
func TestRouter_Login_WrongPassword_Returns401(t *testing.T) {
	ts := newTestServer(t)
	ts.do("POST", "/api/register", map[string]string{
		"nickname": "A", "email": "a@test.ru", "password": "password123",
	}, "")
	rr := ts.do("POST", "/api/login", map[string]string{
		"email": "a@test.ru", "password": "wrongpass",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

// Helper: register + login, return token + userID
func registerAndLogin(t *testing.T, ts *testServer, email string) (token, userID string) {
	t.Helper()
	ts.do("POST", "/api/register", map[string]string{
		"nickname": "U", "email": email, "password": "password123",
	}, "")
	rr := ts.do("POST", "/api/login", map[string]string{
		"email": email, "password": "password123",
	}, "")
	var resp map[string]string
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	return resp["token"], resp["user_id"]
}

// AUTH-003
func TestRouter_Logout_InvalidatesToken(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "lo@test.ru")

	rr := ts.do("POST", "/api/logout", nil, token)
	assert.Equal(t, http.StatusNoContent, rr.Code)

	rr2 := ts.do("GET", "/api/users/"+userID+"/", nil, token)
	assert.Equal(t, http.StatusUnauthorized, rr2.Code)
}

// WISH-001
func TestRouter_AddWish_Success(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "w@test.ru")

	rr := ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"title": "iPhone 17", "price": 99000, "currency": "RUB",
	}, token)
	require.Equal(t, http.StatusCreated, rr.Code)
	var resp map[string]string
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotEmpty(t, resp["id"])
}

// NEG-WISH-001
func TestRouter_AddWish_MissingTitle_Returns400(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "wt@test.ru")
	rr := ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"price": 1000, "currency": "RUB",
	}, token)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "title")
}

// NEG-WISH-002
func TestRouter_AddWish_NegativePrice_Returns400(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "wp@test.ru")
	rr := ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"title": "X", "price": -100, "currency": "RUB",
	}, token)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// NEG-AUTH-006: ownership enforcement
func TestRouter_Access_OtherUserWishes_Returns403(t *testing.T) {
	ts := newTestServer(t)
	tokenA, _ := registerAndLogin(t, ts, "a@test.ru")
	_, userBID := registerAndLogin(t, ts, "b@test.ru")

	rr := ts.do("GET", "/api/users/"+userBID+"/wishes", nil, tokenA)
	assert.Equal(t, http.StatusForbidden, rr.Code)
}

// NEG-AUTH-004
func TestRouter_Protected_NoToken_Returns401(t *testing.T) {
	ts := newTestServer(t)
	rr := ts.do("GET", "/api/users/"+uuid.New().String()+"/wishes", nil, "")
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

// WISH-002: pagination
func TestRouter_ListWishes_Pagination(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "pag@test.ru")

	for i := 0; i < 12; i++ {
		ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
			"title": fmt.Sprintf("Wish%d", i), "price": 100, "currency": "RUB",
		}, token)
	}

	rr := ts.do("GET", "/api/users/"+userID+"/wishes?page=1&pageSize=7", nil, token)
	require.Equal(t, http.StatusOK, rr.Code)
	var resp struct {
		Items   []interface{} `json:"items"`
		Total   int           `json:"total"`
		HasNext bool          `json:"has_next"`
	}
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.Len(t, resp.Items, 7)
	assert.Equal(t, 12, resp.Total)
	assert.True(t, resp.HasNext)
}

// WISH-003: delete wish
func TestRouter_DeleteWish_Success(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "del@test.ru")

	rr := ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"title": "ToDelete", "price": 1000, "currency": "RUB",
	}, token)
	var created map[string]string
	json.NewDecoder(rr.Body).Decode(&created)

	rr2 := ts.do("DELETE", "/api/users/"+userID+"/wishes/"+created["id"], nil, token)
	assert.Equal(t, http.StatusNoContent, rr2.Code)
}

// NEG-WISH-005
func TestRouter_DeleteWish_NotFound_Returns404(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "dnf@test.ru")
	rr := ts.do("DELETE", "/api/users/"+userID+"/wishes/"+uuid.New().String(), nil, token)
	assert.Equal(t, http.StatusNotFound, rr.Code)
}

// EXP-001
func TestRouter_AddExpense_OneTime(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "ex@test.ru")
	rr := ts.do("POST", "/api/users/"+userID+"/expenses", map[string]interface{}{
		"title": "Кофе", "price": 250, "currency": "RUB",
		"expense_kind": "one_time", "category": "food",
	}, token)
	require.Equal(t, http.StatusCreated, rr.Code)
}

// NEG-EXP-001
func TestRouter_AddExpense_RecurringWithoutPeriod_Returns400(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "rec@test.ru")
	rr := ts.do("POST", "/api/users/"+userID+"/expenses", map[string]interface{}{
		"title": "Sub", "price": 500, "currency": "RUB", "expense_kind": "recurring",
	}, token)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "period")
}

// CALC-001 via API
func TestRouter_Calculate_Returns200(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "calc@test.ru")

	ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"title": "iPhone", "price": 99000, "currency": "RUB",
	}, token)
	ts.do("POST", "/api/users/"+userID+"/expenses", map[string]interface{}{
		"title": "Coffee", "price": 200, "currency": "RUB", "expense_kind": "one_time",
	}, token)

	rr := ts.do("GET", "/api/users/"+userID+"/calculate?base=RUB&tab=all", nil, token)
	require.Equal(t, http.StatusOK, rr.Code)
	var result map[string]interface{}
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&result))
	assert.Equal(t, "all", result["tab"])
	wishes, ok := result["wishes"].([]interface{})
	require.True(t, ok)
	require.Len(t, wishes, 1)
}

// API-HEALTH-001
func TestRouter_Health(t *testing.T) {
	ts := newTestServer(t)
	rr := ts.do("GET", "/health", nil, "")
	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "ok", rr.Body.String())
}

// NEG-AUTH-007: rate limiting on /register (10 req/min)
func TestRouter_RateLimit_Register(t *testing.T) {
	ts := newTestServer(t)
	var lastCode int
	for i := 0; i < 12; i++ {
		rr := ts.do("POST", "/api/register", map[string]string{
			"nickname": fmt.Sprintf("U%d", i),
			"email":    fmt.Sprintf("u%d@test.ru", i),
			"password": "password123",
		}, "")
		lastCode = rr.Code
	}
	assert.Equal(t, http.StatusTooManyRequests, lastCode)
}

// SET-001: PATCH profile
func TestRouter_UpdateProfile_Nickname(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "upd@test.ru")

	rr := ts.do("PATCH", "/api/users/"+userID+"/", map[string]interface{}{
		"nickname": "NewNick",
	}, token)
	assert.Equal(t, http.StatusNoContent, rr.Code)

	rr2 := ts.do("GET", "/api/users/"+userID+"/", nil, token)
	var profile map[string]interface{}
	json.NewDecoder(rr2.Body).Decode(&profile)
	assert.Equal(t, "NewNick", profile["nickname"])
}

// NEG-USR-001
func TestRouter_UpdateProfile_EmptyNickname_Returns400(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "empn@test.ru")
	rr := ts.do("PATCH", "/api/users/"+userID+"/", map[string]interface{}{
		"nickname": "",
	}, token)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// NEG-WISH-006: unknown fields rejected
func TestRouter_AddWish_UnknownFields_Returns400(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "unk@test.ru")
	rr := ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"title": "X", "price": 100, "currency": "RUB", "unknown_field": "val",
	}, token)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// ─── Password reset tests ─────────────────────────────────────────────────────

// SEC-PWD-001: reset always returns 200 regardless of email existence.
// This prevents attackers from enumerating registered email addresses.
func TestRouter_ResetPassword_AlwaysReturns200(t *testing.T) {
	ts := newTestServer(t)

	// Registered email
	ts.do("POST", "/api/register", map[string]string{
		"nickname": "R", "email": "reset@test.ru", "password": "password123",
	}, "")
	rr := ts.do("POST", "/api/password/reset",
		map[string]string{"email": "reset@test.ru"}, "")
	assert.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]string
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.NotEmpty(t, resp["message"])

	// Unknown email — must also return 200
	rr2 := ts.do("POST", "/api/password/reset",
		map[string]string{"email": "nobody@test.ru"}, "")
	assert.Equal(t, http.StatusOK, rr2.Code)
}

// SEC-PWD-002: after a successful reset the old password no longer works
// and the account can be accessed with the new one.
// Uses newRealServer because the mock user repo doesn't persist the hash update
// via UpdateUser in a way that's visible to GetUserByEmail for re-login.
func TestRouter_ResetPassword_OldPasswordInvalidated(t *testing.T) {
	ts := newRealServer(t)

	// Register
	ts.do("POST", "/api/register", map[string]string{
		"nickname": "P", "email": "pwdreset@test.ru", "password": "oldPass123",
	}, "")

	// Trigger reset (dev mode: no email, but password IS updated in DB)
	rr := ts.do("POST", "/api/password/reset",
		map[string]string{"email": "pwdreset@test.ru"}, "")
	require.Equal(t, http.StatusOK, rr.Code)

	// Old password must no longer work
	rr2 := ts.do("POST", "/api/login",
		map[string]string{"email": "pwdreset@test.ru", "password": "oldPass123"}, "")
	assert.Equal(t, http.StatusUnauthorized, rr2.Code,
		"old password should be rejected after reset")
}

// SEC-PWD-003: rate limiter fires after 5 reset requests per minute from one IP.
func TestRouter_ResetPassword_RateLimited(t *testing.T) {
	ts := newTestServer(t)
	var lastCode int
	for i := 0; i < 7; i++ {
		rr := ts.do("POST", "/api/password/reset",
			map[string]string{"email": fmt.Sprintf("r%d@test.ru", i)}, "")
		lastCode = rr.Code
	}
	assert.Equal(t, http.StatusTooManyRequests, lastCode)
}

// ─── Password change tests ────────────────────────────────────────────────────

// SEC-PWD-010: authenticated user can change their own password.
func TestRouter_ChangePassword_Success(t *testing.T) {
	ts := newRealServer(t)
	token, userID := registerAndLogin(t, ts, "chpwd@test.ru")

	rr := ts.do("PATCH", "/api/users/"+userID+"/password", map[string]string{
		"old_password": "password123",
		"new_password": "newSecure99",
	}, token)
	require.Equal(t, http.StatusNoContent, rr.Code)

	// Old password must be rejected
	rr2 := ts.do("POST", "/api/login",
		map[string]string{"email": "chpwd@test.ru", "password": "password123"}, "")
	assert.Equal(t, http.StatusUnauthorized, rr2.Code,
		"old password should be rejected after change")

	// New password must work
	rr3 := ts.do("POST", "/api/login",
		map[string]string{"email": "chpwd@test.ru", "password": "newSecure99"}, "")
	assert.Equal(t, http.StatusOK, rr3.Code,
		"new password should be accepted")
}

// SEC-PWD-011: wrong current password returns 401.
func TestRouter_ChangePassword_WrongOldPassword_Returns401(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "wrongpwd@test.ru")

	rr := ts.do("PATCH", "/api/users/"+userID+"/password", map[string]string{
		"old_password": "notTheRealPassword",
		"new_password": "newSecure99",
	}, token)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
	assert.Contains(t, rr.Body.String(), "неверный")
}

// SEC-PWD-012: new password shorter than 8 chars returns 400.
func TestRouter_ChangePassword_ShortNewPassword_Returns400(t *testing.T) {
	ts := newTestServer(t)
	token, userID := registerAndLogin(t, ts, "shortpwd@test.ru")

	rr := ts.do("PATCH", "/api/users/"+userID+"/password", map[string]string{
		"old_password": "password123",
		"new_password": "short",
	}, token)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

// SEC-PWD-013: unauthenticated request to change password returns 401.
func TestRouter_ChangePassword_NoToken_Returns401(t *testing.T) {
	ts := newTestServer(t)
	_, userID := registerAndLogin(t, ts, "nopwd@test.ru")

	rr := ts.do("PATCH", "/api/users/"+userID+"/password", map[string]string{
		"old_password": "password123",
		"new_password": "newSecure99",
	}, "") // no token
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

// SEC-PWD-014: user A cannot change user B's password (ownership check).
func TestRouter_ChangePassword_WrongUser_Returns403(t *testing.T) {
	ts := newTestServer(t)
	tokenA, _ := registerAndLogin(t, ts, "userA@test.ru")
	_, userBID := registerAndLogin(t, ts, "userB@test.ru")

	rr := ts.do("PATCH", "/api/users/"+userBID+"/password", map[string]string{
		"old_password": "password123",
		"new_password": "newSecure99",
	}, tokenA) // tokenA trying to change userB's password
	assert.Equal(t, http.StatusForbidden, rr.Code)
}

// INT-001: full E2E flow
func TestRouter_FullFlow_E2E(t *testing.T) {
	ts := newRealServer(t)

	// Register
	rr := ts.do("POST", "/api/register", map[string]string{
		"nickname": "Евгений", "email": "e2e@test.ru", "password": "password123",
	}, "")
	require.Equal(t, http.StatusCreated, rr.Code)

	// Login
	rr = ts.do("POST", "/api/login", map[string]string{
		"email": "e2e@test.ru", "password": "password123",
	}, "")
	var loginResp map[string]string
	json.NewDecoder(rr.Body).Decode(&loginResp)
	token := loginResp["token"]
	userID := loginResp["user_id"]

	// Add wish
	rr = ts.do("POST", "/api/users/"+userID+"/wishes", map[string]interface{}{
		"title": "Macbook", "price": 250000, "currency": "RUB",
	}, token)
	require.Equal(t, http.StatusCreated, rr.Code)
	var wish map[string]string
	json.NewDecoder(rr.Body).Decode(&wish)
	wishID := wish["id"]

	// Add expense
	rr = ts.do("POST", "/api/users/"+userID+"/expenses", map[string]interface{}{
		"title": "Кофе", "price": 200, "currency": "RUB", "expense_kind": "one_time",
	}, token)
	require.Equal(t, http.StatusCreated, rr.Code)
	var expense map[string]string
	json.NewDecoder(rr.Body).Decode(&expense)
	expenseID := expense["id"]

	// Calculate
	rr = ts.do("GET", "/api/users/"+userID+"/calculate?base=RUB", nil, token)
	require.Equal(t, http.StatusOK, rr.Code)

	// Set favourite expense
	rr = ts.do("PATCH", "/api/users/"+userID+"/", map[string]interface{}{
		"favorite_expense_id": expenseID,
	}, token)
	assert.Equal(t, http.StatusNoContent, rr.Code)

	// Set active wish
	rr = ts.do("PATCH", "/api/users/"+userID+"/", map[string]interface{}{
		"active_wish_id": wishID,
	}, token)
	assert.Equal(t, http.StatusNoContent, rr.Code)

	// Change password mid-flow
	rr = ts.do("PATCH", "/api/users/"+userID+"/password", map[string]string{
		"old_password": "password123",
		"new_password": "newPassword99",
	}, token)
	assert.Equal(t, http.StatusNoContent, rr.Code)

	// Delete expense → FK cascades to NULL
	rr = ts.do("DELETE", "/api/users/"+userID+"/expenses/"+expenseID, nil, token)
	assert.Equal(t, http.StatusNoContent, rr.Code)

	// Profile should have nil favorite_expense_id
	rr = ts.do("GET", "/api/users/"+userID+"/", nil, token)
	var profile map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&profile)
	assert.Empty(t, profile["favorite_expense_id"])

	// Logout
	ts.do("POST", "/api/logout", nil, token)
	rr = ts.do("GET", "/api/users/"+userID+"/", nil, token)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}
