package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/password"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

type AuthUsecase struct {
	users      repository.UserRepositoryInterface
	sessions   repository.SessionRepositoryInterface
	sessionTTL time.Duration
}

func New(
	users repository.UserRepositoryInterface,
	sessions repository.SessionRepositoryInterface,
	sessionTTL time.Duration,
) *AuthUsecase {
	if sessionTTL <= 0 {
		sessionTTL = 24 * time.Hour
	}

	return &AuthUsecase{users: users, sessions: sessions, sessionTTL: sessionTTL}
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
