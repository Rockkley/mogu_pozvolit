package tests

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/password"
	authUC "mogu_pozvolit/internal/domain/usecase/auth"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/testutil"
)

func newAuthUsecase(users *testutil.MockUserRepository, sessions *testutil.MockSessionRepository) *authUC.AuthUsecase {
	// Empty bot token disables Telegram auth in tests.
	return authUC.New(users, sessions, 24*time.Hour, "")
}

func seedUserWithHash(t *testing.T, repo *testutil.MockUserRepository, email, plain string) entity.User {
	t.Helper()
	hash, err := password.Hash(plain)
	require.NoError(t, err)
	u := entity.User{
		ID:             uuid.New(),
		Nickname:       "Тест",
		Email:          email,
		PasswordHash:   hash,
		SalaryCurrency: "RUB",
	}
	repo.Seed(u)
	return u
}

// AUTH-002: Successful login returns token, userID, nickname
func TestLogin_Success(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	u := seedUserWithHash(t, users, "ivan@test.ru", "password123")

	token, userID, nickname, err := uc.Login(context.Background(), dto.LoginDTO{
		Email:    "ivan@test.ru",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, u.ID, userID)
	assert.Equal(t, u.Nickname, nickname)
	assert.Len(t, token, 64, "token should be 64-char hex (32 random bytes)")
}

// SEC-002: SHA-256 of token must be stored in sessions, not the token itself
func TestLogin_TokenHashedInSession(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)
	seedUserWithHash(t, users, "sec@test.ru", "password123")

	token, _, _, err := uc.Login(context.Background(), dto.LoginDTO{
		Email: "sec@test.ru", Password: "password123",
	})
	require.NoError(t, err)

	// Derive expected hash
	h := sha256.Sum256([]byte(token))
	expectedHash := hex.EncodeToString(h[:])

	// Validate: sessions repo holds hash, not raw token
	_, getErr := sessions.GetByTokenHash(context.Background(), expectedHash)
	assert.NoError(t, getErr, "session should exist under SHA-256(token)")

	// Raw token must NOT be a key in sessions
	_, rawErr := sessions.GetByTokenHash(context.Background(), token)
	assert.Error(t, rawErr, "raw token should NOT be stored as session key")
}

// AUTH-002 supplement: expires_at ≈ now + 24h
func TestLogin_SessionExpiry(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)
	seedUserWithHash(t, users, "exp@test.ru", "password123")

	before := time.Now()
	token, _, _, err := uc.Login(context.Background(), dto.LoginDTO{
		Email: "exp@test.ru", Password: "password123",
	})
	require.NoError(t, err)

	h := sha256.Sum256([]byte(token))
	sess, _ := sessions.GetByTokenHash(context.Background(), hex.EncodeToString(h[:]))

	expectedExpiry := before.Add(24 * time.Hour)
	diff := sess.ExpiresAt.Sub(expectedExpiry)
	assert.Less(t, diff.Abs(), 5*time.Second, "expires_at should be ≈ now+24h")
}

// NEG-AUTH-002: Wrong password returns ErrInvalidCredentials
func TestLogin_WrongPassword(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)
	seedUserWithHash(t, users, "ivan@test.ru", "password123")

	_, _, _, err := uc.Login(context.Background(), dto.LoginDTO{
		Email:    "ivan@test.ru",
		Password: "wrongpassword",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)
	assert.Equal(t, 0, sessions.Count(), "no session should be created on failed login")
}

// NEG-AUTH-003: Non-existent email returns same error (no enumeration)
func TestLogin_NonExistentEmail(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	_, _, _, err := uc.Login(context.Background(), dto.LoginDTO{
		Email:    "nobody@test.ru",
		Password: "password123",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials, "must use same error to prevent email enumeration")
}

// AUTH-003: Logout deletes the session
func TestLogout_Success(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)
	seedUserWithHash(t, users, "ivan@test.ru", "password123")

	token, _, _, _ := uc.Login(context.Background(), dto.LoginDTO{
		Email: "ivan@test.ru", Password: "password123",
	})
	require.Equal(t, 1, sessions.Count())

	err := uc.Logout(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, 0, sessions.Count())
}

// INT-006: Logout removes only the specific session token
func TestLogout_RemovesOnlySpecificSession(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)
	seedUserWithHash(t, users, "ivan@test.ru", "password123")

	// Two logins = two sessions
	tokenA, _, _, _ := uc.Login(context.Background(), dto.LoginDTO{
		Email: "ivan@test.ru", Password: "password123",
	})
	_, _, _, _ = uc.Login(context.Background(), dto.LoginDTO{
		Email: "ivan@test.ru", Password: "password123",
	})
	require.Equal(t, 2, sessions.Count())

	_ = uc.Logout(context.Background(), tokenA)
	assert.Equal(t, 1, sessions.Count(), "only one session should remain")
}

// AUTH-005: Expired token returns error
func TestValidateToken_ExpiredSession(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	// Manually insert an expired session
	expiredToken := "aaaaaabbbbbbccccccddddddeeeeeeffffffff00000011111122222233333344"
	h := sha256.Sum256([]byte(expiredToken))
	_ = sessions.CreateSession(context.Background(), entity.Session{
		TokenHash: hex.EncodeToString(h[:]),
		UserID:    uuid.New(),
		ExpiresAt: time.Now().Add(-1 * time.Hour), // expired
	})

	_, err := uc.ValidateToken(context.Background(), expiredToken)
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrInvalidToken)
	assert.Equal(t, 0, sessions.Count(), "expired session should be auto-deleted")
}

// NEG-AUTH-005: Completely invalid token
func TestValidateToken_InvalidToken(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	_, err := uc.ValidateToken(context.Background(), "not_a_real_token")
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrInvalidToken)
}

// AUTH-002: Token uniqueness across logins
func TestLogin_TokenUniqueness(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)
	seedUserWithHash(t, users, "ivan@test.ru", "password123")

	tokens := make(map[string]struct{})
	for i := 0; i < 10; i++ {
		tok, _, _, err := uc.Login(context.Background(), dto.LoginDTO{
			Email: "ivan@test.ru", Password: "password123",
		})
		require.NoError(t, err)
		tokens[tok] = struct{}{}
	}
	assert.Len(t, tokens, 10, "all 10 tokens must be unique")
}

// AUTH-006: DeleteExpiredSessions background cleanup
func TestDeleteExpiredSessions(t *testing.T) {
	sessions := testutil.NewMockSessionRepository()

	// Active session
	_ = sessions.CreateSession(context.Background(), entity.Session{
		TokenHash: "activehash",
		UserID:    uuid.New(),
		ExpiresAt: time.Now().Add(time.Hour),
	})
	// Expired session
	_ = sessions.CreateSession(context.Background(), entity.Session{
		TokenHash: "expiredhash",
		UserID:    uuid.New(),
		ExpiresAt: time.Now().Add(-time.Hour),
	})

	require.Equal(t, 2, sessions.Count())
	_ = sessions.DeleteExpiredSessions(context.Background())
	assert.Equal(t, 1, sessions.Count(), "only expired session removed")
}

// BOUND-001..003: DTO validation (password length)
func TestLoginDTO_Validate(t *testing.T) {
	cases := []struct {
		name    string
		dto     dto.LoginDTO
		wantErr bool
	}{
		{"valid", dto.LoginDTO{Email: "a@b.c", Password: "12345678"}, false},
		{"password 7 chars", dto.LoginDTO{Email: "a@b.c", Password: "1234567"}, true},
		{"password empty", dto.LoginDTO{Email: "a@b.c", Password: ""}, true},
		{"invalid email", dto.LoginDTO{Email: "notanemail", Password: "12345678"}, true},
		{"empty email", dto.LoginDTO{Email: "", Password: "12345678"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.dto.Validate()
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TG-001: LoginWithTelegram returns error when bot token is not configured
func TestLoginWithTelegram_NotConfigured(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions) // empty bot token

	_, _, _, err := uc.LoginWithTelegram(context.Background(), dto.TelegramAuthDTO{
		ID:        12345,
		FirstName: "Test",
		AuthDate:  time.Now().Unix(),
		Hash:      "fakehash",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not configured")
}

// TG-002: LinkTelegram returns error when bot token is not configured
func TestLinkTelegram_NotConfigured(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	err := uc.LinkTelegram(context.Background(), uuid.New(), dto.TelegramAuthDTO{
		ID:       12345,
		AuthDate: time.Now().Unix(),
		Hash:     "fakehash",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not configured")
}

// TG-003: UnlinkTelegram on a user with no telegram is a no-op
func TestUnlinkTelegram_AlreadyUnlinked(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	userID := uuid.New()
	users.Seed(entity.User{
		ID: userID, Email: "u@test.ru",
		PasswordHash:   "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
		SalaryCurrency: "RUB",
	})

	// TelegramID is nil, so UnlinkTelegram returns early before d is ever
	// inspected — an empty DTO is fine here regardless of its contents.
	err := uc.UnlinkTelegram(context.Background(), userID, dto.UnlinkTelegramDTO{})
	require.NoError(t, err) // idempotent
}

// TG-004: UnlinkTelegram fails when the account has no password and the
// caller provides no replacement credentials (would strand the account).
func TestUnlinkTelegram_NoPassword_NoCredentials(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	tgID := int64(99999)
	userID := uuid.New()
	users.Seed(entity.User{
		ID:             userID,
		Email:          "tg_99999@telegram.local",
		PasswordHash:   "", // pure-Telegram user — no password
		TelegramID:     &tgID,
		SalaryCurrency: "RUB",
	})

	err := uc.UnlinkTelegram(context.Background(), userID, dto.UnlinkTelegramDTO{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "email")
}

// TG-005: UnlinkTelegram succeeds and sets email+password atomically with
// the unlink when the account has none and valid credentials are supplied.
func TestUnlinkTelegram_NoPassword_WithCredentials_Succeeds(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	tgID := int64(88888)
	userID := uuid.New()
	users.Seed(entity.User{
		ID:             userID,
		Nickname:       "TGUser",
		Email:          "tg_88888@telegram.local",
		PasswordHash:   "",
		TelegramID:     &tgID,
		SalaryCurrency: "RUB",
	})

	err := uc.UnlinkTelegram(context.Background(), userID, dto.UnlinkTelegramDTO{
		Email:    "real@test.ru",
		Password: "brandNewPass1",
	})
	require.NoError(t, err)

	updated, ok := users.Get(userID)
	require.True(t, ok)
	assert.Nil(t, updated.TelegramID)
	assert.Empty(t, updated.TelegramUsername)
	assert.Equal(t, "real@test.ru", updated.Email)
	assert.NotEmpty(t, updated.PasswordHash)
	assert.True(t, password.Verify(updated.PasswordHash, "brandNewPass1"))
}

// TG-006: UnlinkTelegram rejects an email already used by a different account.
func TestUnlinkTelegram_NoPassword_EmailTaken(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	seedUserWithHash(t, users, "taken@test.ru", "somepassword")

	tgID := int64(77777)
	userID := uuid.New()
	users.Seed(entity.User{
		ID:             userID,
		Email:          "tg_77777@telegram.local",
		PasswordHash:   "",
		TelegramID:     &tgID,
		SalaryCurrency: "RUB",
	})

	err := uc.UnlinkTelegram(context.Background(), userID, dto.UnlinkTelegramDTO{
		Email:    "taken@test.ru",
		Password: "brandNewPass1",
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrEmailTaken)
}

// TG-007: UnlinkTelegram ignores d entirely (no validation) when the
// account already has a password.
func TestUnlinkTelegram_WithPassword_IgnoresCredentials(t *testing.T) {
	users := testutil.NewMockUserRepository()
	sessions := testutil.NewMockSessionRepository()
	uc := newAuthUsecase(users, sessions)

	tgID := int64(66666)
	u := seedUserWithHash(t, users, "already@test.ru", "existingPass1")
	u.TelegramID = &tgID
	require.NoError(t, users.UpdateUser(context.Background(), u))

	// Empty DTO would fail Validate() if it were checked — it must not be,
	// since the account already has a password.
	err := uc.UnlinkTelegram(context.Background(), u.ID, dto.UnlinkTelegramDTO{})
	require.NoError(t, err)

	updated, ok := users.Get(u.ID)
	require.True(t, ok)
	assert.Nil(t, updated.TelegramID)
	assert.Equal(t, "already@test.ru", updated.Email, "email must be untouched")
}
