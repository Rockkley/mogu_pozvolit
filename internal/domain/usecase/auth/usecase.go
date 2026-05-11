package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
	"time"
)

const sessionTTL = 24 * time.Hour

type AuthUsecase struct {
	users    repository.UserRepositoryInterface
	sessions repository.SessionRepositoryInterface
}

func NewAuthUsecase(users repository.UserRepositoryInterface, sessions repository.SessionRepositoryInterface) *AuthUsecase {
	return &AuthUsecase{users: users, sessions: sessions}
}

func (a *AuthUsecase) Login(ctx context.Context, d dto.LoginDTO) (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}

	user, err := a.users.GetByEmail(ctx, d.Email)

	if err != nil {
		return "", apperrors.ErrInvalidCredentials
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
		ExpiresAt: time.Now().Add(sessionTTL),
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
		return uuid.Nil, apperrors.ErrInvalidToken
	}

	if session.IsExpired() {
		err = a.sessions.DeleteSession(ctx, token)

		if err != nil {
			return uuid.Nil, fmt.Errorf("delete expired session: %w", err)
		}

		return uuid.Nil, apperrors.ErrTokenExpired
	}

	return session.UserID, nil
}

func generateToken() (token, tokenHash string, err error) {
	b := make([]byte, 32)

	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("read random bytes: %w", err)
	}

	token = hex.EncodeToString(b)
	tokenHash = hashToken(token)

	return token, tokenHash, nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))

	return hex.EncodeToString(h[:])
}
