package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/domain/usecase/dto"
	"mogu_pozvolit/internal/repository"
)

const sessionTTL = 24 * time.Hour

// AuthUsecase handles authentication and session lifecycle.
// Separated from UserUsecase: user management and auth change for different reasons.
type AuthUsecase struct {
	users    repository.UserRepositoryInterface
	sessions repository.SessionRepositoryInterface
}

func New(users repository.UserRepositoryInterface, sessions repository.SessionRepositoryInterface) *AuthUsecase {
	return &AuthUsecase{users: users, sessions: sessions}
}

// Login verifies credentials and returns an opaque bearer token.
// The raw token is returned to the caller; only its SHA-256 hash is persisted.
func (a *AuthUsecase) Login(ctx context.Context, d dto.LoginDTO) (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}

	user, err := a.users.GetByEmail(ctx, d.Email)
	if err != nil {
		// Do not distinguish "user not found" from "wrong password" —
		// both return the same error to prevent user enumeration.
		return "", apperrors.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(d.Password)); err != nil {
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
	if err := a.sessions.CreateSession(ctx, session); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return token, nil
}

// Logout deletes the session associated with the token.
// Idempotent: deleting a non-existent session is not an error.
func (a *AuthUsecase) Logout(ctx context.Context, token string) error {
	return a.sessions.DeleteSession(ctx, hashToken(token))
}

// ValidateToken checks the token hash in the DB and returns the owner's userID.
// Expired sessions are lazily deleted on validation.
func (a *AuthUsecase) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	session, err := a.sessions.GetByTokenHash(ctx, hashToken(token))
	if err != nil {
		return uuid.Nil, apperrors.ErrInvalidToken
	}
	if session.IsExpired() {
		_ = a.sessions.DeleteSession(ctx, session.TokenHash) // lazy cleanup
		return uuid.Nil, apperrors.ErrInvalidToken
	}
	return session.UserID, nil
}

// generateToken creates a cryptographically secure random token.
// Returns both the raw token (sent to client) and its hash (stored in DB).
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
