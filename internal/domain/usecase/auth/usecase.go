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
	"golang.org/x/crypto/bcrypt"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

const sessionTTL = 24 * time.Hour // FIXME move to config or env

type AuthUsecase struct {
	users    repository.UserRepositoryInterface
	sessions repository.SessionRepositoryInterface
}

func New(users repository.UserRepositoryInterface, sessions repository.SessionRepositoryInterface) *AuthUsecase {
	return &AuthUsecase{users: users, sessions: sessions}
}

func (a *AuthUsecase) Login(ctx context.Context, d dto.LoginDTO) (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}

	var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), bcrypt.DefaultCost)

	user, err := a.users.GetUserByEmail(ctx, d.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(d.Password))
			return "", apperrors.ErrInvalidCredentials
		}
		return "", fmt.Errorf("get user: %w", err)
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(d.Password)); err != nil {
		return "", apperrors.ErrInvalidCredentials
	}

	token, tokenHash, err := generateToken()

	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	session := entity.Session{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(sessionTTL),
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

	if errors.Is(err, apperrors.ErrSessionNotFound) {
		return uuid.Nil, apperrors.ErrInvalidToken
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
