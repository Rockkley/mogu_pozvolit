package auth

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"mogu_pozvolit/internal/repository"
	"time"
)

type AuthUsecase struct {
	users    repository.UserRepository    // нужен чтобы найти юзера по email
	sessions repository.SessionRepository // нужен чтобы создать/удалить сессию
}

func (a *AuthUsecase) Login(ctx context.Context, d dto.LoginDTO) (string, error) {
	user, err := a.users.GetByEmail(ctx, d.Email)
	if err != nil {
		return "", ErrInvalidCredentials // не раскрываем причину
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(d.Password)); err != nil {
		return "", ErrInvalidCredentials
	}
	token := generateSecureToken() // crypto/rand, 32 байта, hex
	session := entity.Session{
		Token:     token,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	if err := a.sessions.CreateSession(ctx, session); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return token, nil
}

func (a *AuthUsecase) Logout(ctx context.Context, token string) error {
	return a.sessions.DeleteSession(ctx, token)
}

func (a *AuthUsecase) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	session, err := a.sessions.GetByToken(ctx, token)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	if session.IsExpired() {
		_ = a.sessions.DeleteSession(ctx, token) // ленивая очистка
		return uuid.Nil, ErrTokenExpired
	}
	return session.UserID, nil
}
