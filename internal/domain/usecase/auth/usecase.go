package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"mogu_pozvolit/internal/telegram"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/password"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

const defaultCurrency = "RUB"

type AuthUsecase struct {
	users      repository.UserRepositoryInterface
	sessions   repository.SessionRepositoryInterface
	sessionTTL time.Duration
	botToken   string // HMAC secret for Telegram Login Widget verification; empty = disabled
}

func New(
	users repository.UserRepositoryInterface,
	sessions repository.SessionRepositoryInterface,
	sessionTTL time.Duration,
	botToken string,
) *AuthUsecase {
	if sessionTTL <= 0 {
		sessionTTL = 24 * time.Hour
	}

	return &AuthUsecase{users: users, sessions: sessions, sessionTTL: sessionTTL, botToken: botToken}
}

// Login authenticates the user and returns a session token together with the
// user ID and first name so the frontend can store them without a second request.
func (a *AuthUsecase) Login(ctx context.Context, d dto.LoginDTO) (token string, userID uuid.UUID, nickname string, err error) {
	if err = d.Validate(); err != nil {
		return
	}

	user, fetchErr := a.users.GetUserByEmail(ctx, d.Email)

	if fetchErr != nil {
		if errors.Is(fetchErr, apperrors.ErrUserNotFound) {
			// Equalise response time to prevent email enumeration.
			password.TimingSafeCheck(d.Password)
			err = apperrors.ErrInvalidCredentials

			return
		}

		err = fmt.Errorf("get user: %w", fetchErr)

		return
	}

	if !password.Verify(user.PasswordHash, d.Password) {
		err = apperrors.ErrInvalidCredentials

		return
	}

	token, tokenHash, genErr := generateToken()

	if genErr != nil {
		err = fmt.Errorf("generate token: %w", genErr)

		return "", uuid.Nil, "", err
	}

	session := entity.Session{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(a.sessionTTL),
	}

	if createErr := a.sessions.CreateSession(ctx, session); createErr != nil {
		err = fmt.Errorf("create session: %w", createErr)

		return "", uuid.Nil, "", err
	}

	if err = a.users.UpdateLastSeen(ctx, user.ID, time.Now().UTC()); err != nil {
		err = fmt.Errorf("update last seen: %w", err)

		return "", uuid.Nil, "", err
	}

	return token, user.ID, user.Nickname, nil
}

func (a *AuthUsecase) Logout(ctx context.Context, token string) error {
	return a.sessions.DeleteSession(ctx, hashToken(token))
}

func (a *AuthUsecase) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	session, err := a.sessions.GetByTokenHash(ctx, hashToken(token))

	if err != nil {
		if errors.Is(err, apperrors.ErrSessionNotFound) {
			return uuid.Nil, apperrors.ErrInvalidToken
		}

		return uuid.Nil, err
	}

	if session.IsExpired() {
		_ = a.sessions.DeleteSession(ctx, session.TokenHash)

		return uuid.Nil, apperrors.ErrInvalidToken
	}

	return session.UserID, nil
}

// ── Telegram ──────────────────────────────────────────────────────────────────

// LoginWithTelegram authenticates (or auto-registers) a user via the
// Telegram Login Widget.
//
// Flow:
//  1. Verify HMAC-SHA256 signature and freshness.
//  2. Look up user by telegram_id.
//     • Found  → update username if changed, create session.
//     • Missing → create new user with Telegram profile data, create session.
//
// Pure-Telegram users get a generated placeholder email ("tg_<id>@telegram.local")
// and an empty password hash so they cannot log in via email+password until
// they explicitly set a password.
func (a *AuthUsecase) LoginWithTelegram(ctx context.Context, d dto.TelegramAuthDTO) (token string, userID uuid.UUID, nickname string, err error) {
	if a.botToken == "" {
		err = apperrors.NewValidation("Telegram authentication is not configured on this server")
		return
	}

	if verifyErr := telegram.Verify(telegram.AuthData{
		ID:        d.ID,
		FirstName: d.FirstName,
		LastName:  d.LastName,
		Username:  d.Username,
		PhotoURL:  d.PhotoURL,
		AuthDate:  d.AuthDate,
		Hash:      d.Hash,
	}, a.botToken); verifyErr != nil {
		err = apperrors.NewValidation("invalid Telegram authentication data")
		return
	}

	usr, fetchErr := a.users.GetUserByTelegramID(ctx, d.ID)
	if fetchErr != nil {
		if !errors.Is(fetchErr, apperrors.ErrUserNotFound) {
			err = fmt.Errorf("get user by telegram id: %w", fetchErr)
			return
		}

		// No account yet — create one from Telegram profile.
		tgID := d.ID
		nick := d.FirstName
		if d.Username != "" {
			nick = d.Username
		}
		usr = entity.User{
			ID:               uuid.New(),
			Nickname:         nick,
			Email:            fmt.Sprintf("tg_%d@telegram.local", d.ID),
			PasswordHash:     "", // no password — login via Telegram only
			SalaryCurrency:   defaultCurrency,
			DisplayCurrency:  defaultCurrency,
			CushionCurrency:  defaultCurrency,
			CreatedAt:        time.Now().UTC(),
			TelegramID:       &tgID,
			TelegramUsername: d.Username,
		}
		if createErr := a.users.CreateUser(ctx, usr); createErr != nil {
			err = fmt.Errorf("create telegram user: %w", createErr)
			return
		}
	} else if usr.TelegramUsername != d.Username {
		// Update username if the user changed it in Telegram.
		usr.TelegramUsername = d.Username
		// Best-effort: don't fail the login if this update errors.
		_ = a.users.UpdateUser(ctx, usr)
	}

	tokenStr, tokenHash, genErr := generateToken()
	if genErr != nil {
		err = fmt.Errorf("generate token: %w", genErr)
		return
	}

	session := entity.Session{
		TokenHash: tokenHash,
		UserID:    usr.ID,
		ExpiresAt: time.Now().UTC().Add(a.sessionTTL),
	}
	if createErr := a.sessions.CreateSession(ctx, session); createErr != nil {
		err = fmt.Errorf("create session: %w", createErr)
		return
	}

	// Best-effort: don't fail the login if last-seen update errors.
	_ = a.users.UpdateLastSeen(ctx, usr.ID, time.Now().UTC())

	return tokenStr, usr.ID, usr.Nickname, nil
}

// LinkTelegram associates a Telegram account with an existing authenticated user.
func (a *AuthUsecase) LinkTelegram(ctx context.Context, userID uuid.UUID, d dto.TelegramAuthDTO) error {
	if a.botToken == "" {
		return apperrors.NewValidation("Telegram authentication is not configured on this server")
	}

	if verifyErr := telegram.Verify(telegram.AuthData{
		ID:        d.ID,
		FirstName: d.FirstName,
		LastName:  d.LastName,
		Username:  d.Username,
		PhotoURL:  d.PhotoURL,
		AuthDate:  d.AuthDate,
		Hash:      d.Hash,
	}, a.botToken); verifyErr != nil {
		return apperrors.NewValidation("invalid Telegram authentication data")
	}

	// Check whether this Telegram ID is already linked to a different user.
	existing, fetchErr := a.users.GetUserByTelegramID(ctx, d.ID)
	if fetchErr == nil {
		if existing.ID != userID {
			return apperrors.ErrTelegramIDTaken
		}
		// Already linked to this user — idempotent success.
		return nil
	}
	if !errors.Is(fetchErr, apperrors.ErrUserNotFound) {
		return fmt.Errorf("check telegram id: %w", fetchErr)
	}

	usr, err := a.users.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	tgID := d.ID
	usr.TelegramID = &tgID
	usr.TelegramUsername = d.Username

	return a.users.UpdateUser(ctx, usr)
}

// UnlinkTelegram removes the Telegram association from a user.
//
// If the account already has a password, d is ignored entirely — unlinking
// only requires that the account remain reachable via email+password
// afterward, which is already the case.
//
// If the account has no password (pure-Telegram accounts created via
// LoginWithTelegram never set one), d.Email and d.Password are required:
// both are validated, the email is checked for availability, and the
// account's email + password hash are set in the SAME update as the unlink,
// so the account is never left without any way to log back in. Either way,
// the caller's current session is untouched — unlinking never forces a
// logout, since sessions are opaque tokens independent of the password.
func (a *AuthUsecase) UnlinkTelegram(ctx context.Context, userID uuid.UUID, d dto.UnlinkTelegramDTO) error {
	usr, err := a.users.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if usr.TelegramID == nil {
		return nil // already unlinked — idempotent
	}

	if usr.PasswordHash == "" {
		if err = d.Validate(); err != nil {
			return err
		}

		existing, lookupErr := a.users.GetUserByEmail(ctx, d.Email)
		if lookupErr == nil && existing.ID != usr.ID {
			return apperrors.ErrEmailTaken
		}
		if lookupErr != nil && !errors.Is(lookupErr, apperrors.ErrUserNotFound) {
			return fmt.Errorf("check email availability: %w", lookupErr)
		}

		hash, hashErr := password.Hash(d.Password)
		if hashErr != nil {
			return fmt.Errorf("hash password for unlink: %w", hashErr)
		}

		usr.Email = d.Email
		usr.PasswordHash = hash
	}

	usr.TelegramID = nil
	usr.TelegramUsername = ""

	return a.users.UpdateUser(ctx, usr)
}

func generateToken() (token, tokenHash string, err error) {
	b := make([]byte, 32)

	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}

	token = hex.EncodeToString(b)
	tokenHash = hashToken(token)

	return token, tokenHash, nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))

	return hex.EncodeToString(h[:])
}
