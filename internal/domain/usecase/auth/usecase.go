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

func (a *AuthUsecase) Login(ctx context.Context, d dto.LoginDTO) (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}

	user, err := a.users.GetUserByEmail(ctx, d.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			// Equalise response time so attackers cannot enumerate registered
			// emails by measuring how long the response takes.
			password.TimingSafeCheck(d.Password)
			return "", apperrors.ErrInvalidCredentials
		}
		return "", fmt.Errorf("get user: %w", err)
	}

	if !password.Verify(user.PasswordHash, d.Password) {
		return "", apperrors.ErrInvalidCredentials
	}

	token, tokenHash, err := generateToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	session := entity.Session{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(a.sessionTTL),
	}

	if err = a.sessions.CreateSession(ctx, session); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return token, nil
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
